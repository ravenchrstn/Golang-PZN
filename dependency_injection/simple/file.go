package simple

import "fmt"

type File struct {
	Name string
}

func NewFile(name string) (*File, func()) {
	file := &File{Name: name}
	return file, func() {
		file.Close()
	}
}

func (f *File) Close() {
	fmt.Println("closing file", f.Name)
}

type Connection struct {
	*File
}

func (c *Connection) Close() {
	fmt.Println("closing file", c.Name)
}

func NewConnection(file *File) (*Connection, func()) {
	conn := &Connection{File: file}
	return conn, func() {
		conn.Close()
	}
}
