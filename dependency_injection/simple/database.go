package simple

type Database struct {
	Name string
}

type PostgreSQL Database
type MongoDB Database

type DatabaseRepository struct {
	*PostgreSQL
	*MongoDB
	// berhasil karena tipe data PostgreSQL != MongoDB

	// akan error kalau keduanya menggunakan tipe data Database
}

func NewDatabaseRepository(postqresql *PostgreSQL, mongodb *MongoDB) *DatabaseRepository {
	return &DatabaseRepository{
		PostgreSQL: postqresql,
		MongoDB:    mongodb,
	}
}

func NewPostgreSQL() *PostgreSQL {
	return &PostgreSQL{
		Name: "PostgreSQL",
	}
}

func NewMongoDB() *MongoDB {
	return &MongoDB{
		Name: "MongoDB",
	}
}
