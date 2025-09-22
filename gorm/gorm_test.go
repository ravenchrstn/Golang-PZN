package gorm

import (
	"fmt"
	"gorm/model"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

func OpenConnection() *gorm.DB {
	dialect := mysql.Open("root:@tcp(localhost:3306)/golang_gorm?charset=utf8mb4&parseTime=true&loc=Local")
	db, err := gorm.Open(dialect, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
		// silent: no log
		// error : muncul ketika error from db
		// warn : muncul ketika warn + error (default)
		// info : muncul dalam segala kondisi
	})
	if err != nil {
		panic(err)
	}

	return db
}

var db = OpenConnection()

func TestOpenConnection(t *testing.T) {
	assert.NotNil(t, db)
}

func TestExecuteSQL(t *testing.T) {
	err := db.Exec("insert into sample(id, name) values(?, ?)", "1", "Eko").Error
	if err != nil {
		panic(err)
	}
	assert.Nil(t, err)

	err = db.Exec("insert into sample(id, name) values(?, ?)", "2", "Anya").Error
	if err != nil {
		panic(err)
	}
	assert.Nil(t, err)

	err = db.Exec("insert into sample(id, name) values(?, ?)", "3", "Yor").Error
	if err != nil {
		panic(err)
	}
	assert.Nil(t, err)

	err = db.Exec("insert into sample(id, name) values(?, ?)", "4", "Void").Error
	if err != nil {
		panic(err)
	}
	assert.Nil(t, err)
}

func TestRawSQL(t *testing.T) {
	var sample model.Sample
	err := db.Raw("select id, name from sample where id = ?", "1").Scan(&sample).Error
	assert.Nil(t, err)
	assert.Equal(t, "1", sample.Id)

	var samples []model.Sample
	err = db.Raw("select id, name from sample").Scan(&samples).Error
	assert.Nil(t, err)
	assert.Equal(t, 4, len(samples))
}

func TestSqlRow(t *testing.T) {
	var samples []model.Sample

	rows, err := db.Raw("select id, name from sample").Rows()
	assert.Nil(t, err)
	defer rows.Close()

	for rows.Next() {
		var id string
		var name string
		err = rows.Scan(&id, &name)
		assert.Nil(t, err)

		samples = append(samples, model.Sample{
			Id:   id,
			Name: name,
		})
	}

	assert.Equal(t, 4, len(samples))
}

func TestScanRows(t *testing.T) {
	var samples []model.Sample

	rows, err := db.Raw("select id, name from sample").Rows()
	assert.Nil(t, err)
	defer rows.Close()

	for rows.Next() {
		err = db.ScanRows(rows, &samples)
		assert.Nil(t, err)
	}

	assert.Equal(t, 4, len(samples))
}

func TestCreateUser(t *testing.T) {
	// user := model.User{
	// 	ID:       "1",
	// 	Password: "rahasia",
	// 	Name: model.Name{
	// 		FirstName:  "Anya",
	// 		MiddleName: "Forger",
	// 		LastName:   "Christian",
	// 	},
	// 	Information: "Ini akan diignore",
	// }
	var users []model.User
	for i := 16; i < 18; i++ {
		users = append(users, model.User{
			ID:       strconv.Itoa(i),
			Password: "rahasia",
			Name: model.Name{
				FirstName: "User" + strconv.Itoa(i),
			},
			Information: "Ini akan diignore",
		})
	}
	res := db.Create(&users) // dikirim semuanya langsung barengan
	// res := db.CreateInBatches(&users, 3) // akan dikirim per batch (3 user per batch)
	assert.Nil(t, res.Error)
	assert.Equal(t, 4, int(res.RowsAffected))
}

func TestTransaction(t *testing.T) {
	err := db.Transaction(func(tx *gorm.DB) error {
		err := tx.Create(&model.User{
			ID:       "20",
			Password: "rahasia",
			Name: model.Name{
				FirstName:  "Sutanto",
				MiddleName: "Yogzy",
				LastName:   "Kurniawan",
			},
		}).Error

		if err != nil {
			return err
		}

		err = tx.Create(&model.User{
			ID:       "21",
			Password: "rahasia",
			Name: model.Name{
				FirstName:  "Sutanto",
				MiddleName: "Yogzy",
				LastName:   "Kurniawan",
			},
		}).Error

		if err != nil {
			return err
		}

		err = tx.Create(&model.User{
			ID:       "22",
			Password: "rahasia",
			Name: model.Name{
				FirstName:  "Sutanto",
				MiddleName: "Yogzy",
				LastName:   "Kurniawan",
			},
		}).Error

		return err
	})
	assert.Nil(t, err)
}

func TestTransactionError(t *testing.T) {
	err := db.Transaction(func(tx *gorm.DB) error {
		err := tx.Create(&model.User{
			ID:       "31",
			Password: "rahasia",
			Name: model.Name{
				FirstName:  "Sutanto",
				MiddleName: "Yogzy",
				LastName:   "Kurniawan",
			},
		}).Error

		if err != nil {
			return err
		}

		err = tx.Create(&model.User{
			ID:       "1",
			Password: "rahasia",
			Name: model.Name{
				FirstName:  "Sutanto",
				MiddleName: "Yogzy",
				LastName:   "Kurniawan",
			},
		}).Error

		return err

	})
	assert.NotNil(t, err)
}

func TestManualTransaction(t *testing.T) {
	tx := db.Begin()
	defer tx.Rollback() // jaga-jaga kalau terjadi error, maka rollback (kalau sudah commit, dan mencoba rollback, maka tidak ada yang dirollback)

	err := tx.Create(&model.User{
		ID:       "34",
		Password: "rahasia",
		Name: model.Name{
			FirstName:  "Sutanto",
			MiddleName: "Yogzy",
			LastName:   "Kurniawan",
		},
	}).Error
	assert.Nil(t, err)

	err = tx.Create(&model.User{
		ID:       "33",
		Password: "rahasia",
		Name: model.Name{
			FirstName:  "Sutanto",
			MiddleName: "Yogzy",
			LastName:   "Kurniawan",
		},
	}).Error
	assert.Nil(t, err)

	if err == nil {
		tx.Commit()
	}
}

func TestQuerySingleObject(t *testing.T) {
	user := model.User{}
	res := db.First(&user)
	assert.Nil(t, res.Error)
	assert.Equal(t, "1", user.ID)

	user = model.User{}
	res = db.Last(&user)
	assert.Nil(t, res.Error)
	assert.Equal(t, "9", user.ID)
}

func TestQueryInlineCondition(t *testing.T) {
	user := model.User{}
	err := db.Take(&user, "id = ?", "5").Error
	assert.Nil(t, err)
	assert.Equal(t, "5", user.ID)
}

func TestQueryAllObjects(t *testing.T) {
	user := []model.User{}
	err := db.Find(&user, "id in ?", []string{"1", "2", "3", "4"}).Error
	assert.Nil(t, err)
	assert.Equal(t, 4, len(user))
}

func TestQueryWhereCondition(t *testing.T) {
	users := []model.User{}
	err := db.Where("first_name like ?", "%User%").Where("password = ?", "rahasia").Find(&users, "id = ?", "5").Error // akan menggunakan AND
	assert.Nil(t, err)
	fmt.Println(len(users))
}

func TestQueryOrOperator(t *testing.T) {
	users := []model.User{}
	err := db.Where("first_name like ?", "%User%").Or("password = ?", "rahasia").Find(&users).Error
	assert.Nil(t, err)
	fmt.Println(len(users))
}

func TestQueryNotOperator(t *testing.T) {
	users := []model.User{}
	err := db.Where("first_name like ?", "%User%").Not("password = ?", "rahasia").Find(&users).Error // Not -> WHERE NOT
	assert.Nil(t, err)
	fmt.Println(len(users))
}

func TestSelectFields(t *testing.T) {
	var users []model.User
	err := db.Select("id", "first_name").Where("first_name like ?", "%User%").Where("password = ?", "rahasia").Find(&users).Error // Not -> WHERE NOT
	assert.Nil(t, err)
	fmt.Println(users)
}

func TestStructCondition(t *testing.T) {
	userCondition := model.User{
		Name: model.Name{
			FirstName: "Anya",
			LastName:  "", // tidak bisa karena dianggap default value sehingga pakai map
		},
		Password: "rahasia",
	}

	var users []model.User
	err := db.Where(userCondition).Find(&users).Error
	assert.Nil(t, err)
	fmt.Println(users)
}

func TestMapCondition(t *testing.T) {
	mapCondition := map[string]any{
		"middle_name": "",
	}

	var users []model.User
	err := db.Where(mapCondition).Find(&users).Error
	assert.Nil(t, err)
	fmt.Println(users)
}

func TestOrderLimitOffset(t *testing.T) {
	var users []model.User
	res := db.Order("id asc, first_name asc").Limit(5).Offset(5).Find(&users)
	assert.Nil(t, res.Error)
	fmt.Println(users)
}

type UserResponse struct {
	ID        string
	FirstName string
	LastName  string
}

func TestQueryNonModel(t *testing.T) {
	users := []UserResponse{}
	err := db.Model(&model.User{}).Select("id", "first_name", "last_name").Find(&users).Error
	assert.Nil(t, err)
	fmt.Println(users)
}

func TestUpdate(t *testing.T) {
	user := model.User{}
	res := db.Take(&user, "id = ?", "1")
	assert.Nil(t, res.Error)

	user.Name.FirstName = "Raven"
	user.Name.MiddleName = ""
	user.Name.LastName = "Christian"
	res = db.Save(&user) // update all data by id (semuanya bahkan yang tidak dirubah valuenya) (kecuali yang CreatedAt karena dari spek gormnya)
	// value yang disave jika tidak memiliki id, maka akan otomatis melakukan create, sebaliknya melakukan update
	assert.Nil(t, res.Error)
}

func TestUpdateSelectedColumns(t *testing.T) {
	// update kolom tertentu saja
	res := db.Model(&model.User{}).Where("id = ?", "1").Updates(map[string]any{ // pakai struct juga bisa
		"middle_name": "",
		"last_name":   "Forger",
	})
	assert.Nil(t, res.Error)

	res = db.Model(&model.User{}).Where("id = ?", "1").Update("first_name", "Anya")
	assert.Nil(t, res.Error)

	res = db.Model(&model.User{}).Where("id = ?", "1").Updates(model.User{
		Name: model.Name{
			FirstName: "Eko",
			LastName:  "Khannedy",
		},
	})

	assert.Nil(t, res.Error)
	user := model.User{}
	res = db.Take(&user, "id = ?", "1")
	assert.Nil(t, res.Error)

	fmt.Println(user)
}

func TestAutoIncrement(t *testing.T) {
	for i := 0; i < 5; i++ {
		userLog := model.UserLog{
			UserID: "1",
			Action: "Test Action",
		}
		res := db.Create(&userLog) // insert into
		assert.Nil(t, res.Error)

		assert.NotEqual(t, 0, userLog.ID)
		// time.Sleep(500)
	}
}

func TestSaveOrUpdate(t *testing.T) {
	userLog := model.UserLog{
		UserID: "1",
		Action: "Test Action",
	}

	res := db.Save(&userLog) // create / insert into (bagus untuk yang primary keynya auto increment)
	assert.Nil(t, res.Error)

	fmt.Println(userLog) // udah ada IDnya
	userLog.UserID = "2"
	res = db.Save(&userLog) // update
	assert.Nil(t, res.Error)
}

func TestSaveOrUpdateNonAutoIncrement(t *testing.T) {
	user := model.User{
		ID: "99",
		Name: model.Name{
			FirstName: "User 99",
		},
	}

	res := db.Save(&user) // update (gagal karena effected rownya 0) -> create
	assert.Nil(t, res.Error)

	user.Name.FirstName = "User 99 Updated"
	res = db.Save(&user) // update
	assert.Nil(t, res.Error)
}

func TestConflict(t *testing.T) {
	user := model.User{
		ID: "99",
		Name: model.Name{
			FirstName: "User 99",
		},
	}

	res := db.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&user)

	assert.Nil(t, res.Error)
}

func TestDelete(t *testing.T) {
	user := model.User{}

	res := db.Take(&user, "id = ?", "15")
	assert.Nil(t, res.Error)
	res = db.Delete(&user)
	assert.Nil(t, res.Error)

	res = db.Delete(&model.User{}, "id = ?", "10")
	assert.Nil(t, res.Error)

	res = db.Where("id = ?", "12").Delete(&model.User{})
	assert.Nil(t, res.Error)
}

func TestSoftDelete(t *testing.T) {
	todo := model.Todo{
		UserID:      "1",
		Title:       "Todo 1",
		Description: "Isi Todo 1",
	}

	fmt.Println(todo) // created_at, dsb itu akan ditambahkan ketika Create, Save, dll

	res := db.Create(&todo)
	assert.Nil(t, res.Error)

	res = db.Delete(&todo)
	fmt.Println(todo)
	assert.Nil(t, res.Error)
	assert.NotNil(t, todo.DeletedAt)

	var todos []model.Todo
	res = db.Find(&todos) // without softdelete
	assert.Nil(t, res.Error)
	assert.Equal(t, 0, len(todos))

	res = db.Unscoped().Find(&todos) // with softdelete, bisa dipakai juga dengan delete
	// res = db.Unscoped().First(&todo, "id = ?", "1")
	// res = db.Unscoped().Delete(&todo) // delete by id
	assert.Nil(t, res.Error)
	assert.Equal(t, 3, len(todos))
}
