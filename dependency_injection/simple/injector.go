//go:build wireinject
// +build wireinject

package simple

import (
	"io"
	"os"

	"github.com/google/wire"
)

func InitializeService(isSuccess bool) (*SimpleService, error) {
	// parameter di sini yang dibuat untuk provider itu bukan dilihat dari kesamaan nama parameternya, tapi kesesuaian tipe datanya (kayanya bukan cuma parameter, tapi juga dalam proses .Build())

	// untuk pakainya, panggil ke wire_gen

	wire.Build(NewSimpleRepository, NewSimpleService)
	return nil, nil
}

func InitializeDatabaseRepository() *DatabaseRepository {
	wire.Build(NewDatabaseRepository, NewMongoDB, NewPostgreSQL)
	return nil
}

var fooSet = wire.NewSet(NewFooService, NewFooRepository)
var barSet = wire.NewSet(NewBarService, NewBarRepository)

func InitializeFooBarService() *FoobarService {
	wire.Build(fooSet, barSet, NewFoobarService)
	return nil
}

var sayHelloSet = wire.NewSet(NewSayHelloImpl, wire.Bind(new(SayHello), new(*SayHelloImpl)))

// bindnya ga perlu dibuat dalam bentuk set, bisa di dalam .Build() nya langsung

func InitializeHelloService() *HelloService {
	wire.Build(sayHelloSet, NewHelloService)
	return nil
}

var fooBarSet = wire.NewSet(NewFoo, NewBar)

func InitializeFooBar() *FooBar {
	// wire.Build(foobarSet, wire.Struct(new(FooBar), "Foo", "Bar"))
	wire.Build(fooBarSet, wire.Struct(new(FooBar), "*"))

	return nil
}

var fooBarValueSet = wire.NewSet(wire.Value(&Foo{}), wire.Value(&Bar{}))

func InitializeFooBarValue() *FooBar {
	// wire.Build(foobarSet, wire.Struct(new(FooBar), "Foo", "Bar"))
	wire.Build(fooBarValueSet, wire.Struct(new(FooBar), "*"))

	return nil
}

// kayanya harusnya lebih ke initialize os.Stdin
func InitializeReader() io.Reader {
	wire.Build(wire.InterfaceValue(new(io.Reader), os.Stdin))
	return nil
}

func InitializeConfiguration() *Configuration {
	wire.Build(NewApplication, wire.FieldsOf(new(*Application), "Configuration"))
	return nil
}

func InitializeConnection(name string) (*Connection, func()) {
	wire.Build(NewFile, NewConnection)
	return nil, nil
}
