package models

import "gorm.io/gorm"

// Contact is a group of fields that the structs below embed, it has no table of its own
// Contact 是一组字段，嵌进下面的模型里，自己没有对应的表
type Contact struct {
	Phone   string
	Address string
}

// Student is a row of the students table
// gorm.Model is embedded with no field name, Contact is embedded twice with field names: contact_phone, backup_phone and so on
//
// Student 是 students 表的一行
// gorm.Model 是匿名嵌套，Contact 是具名嵌套，用了两次：对应 contact_phone、backup_phone 等列
type Student struct {
	gorm.Model
	Name    string
	Contact Contact `gorm:"embedded;embeddedPrefix:contact_"`
	Backup  Contact `gorm:"embedded;embeddedPrefix:backup_"`
}

func (*Student) TableName() string {
	return "students"
}

// Coach is a row of the coaches table, it embeds the same gorm.Model and Contact as Student
// Coach 是 coaches 表的一行，嵌入的 gorm.Model 和 Contact 跟 Student 一样
type Coach struct {
	gorm.Model
	Name    string
	Subject string
	Contact Contact `gorm:"embedded;embeddedPrefix:contact_"`
}

func (*Coach) TableName() string {
	return "coaches"
}
