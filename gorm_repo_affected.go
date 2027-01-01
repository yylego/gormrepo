package gormrepo

import (
	"github.com/pkg/errors"
	"github.com/yylego/gormcnm"
	"gorm.io/gorm"
)

// The methods in this file are the updates and deletes with E at the end of the name, E = ErrorOrNotExist, the type they return, as in FirstE
// In GORM, updates and deletes that match no row succeed, and so do Update, DeleteW and the like
// These ones report it: NotExist is true and the Cause is gorm.ErrRecordNotFound
//
// On MySQL an update counts the rows whose values change, so writing the values a row holds at present is reported as NotExist too
// Put clientFoundRows=true in the MySQL DSN to count the matching rows. PostgreSQL and SQLite count the matching rows with no setting
//
// 这个文件里是名字以 E 结尾的更新和删除，E = ErrorOrNotExist，也就是返回的类型，跟 FirstE 一样
// 在 GORM 里，更新、删除没有匹配到任何行也算成功，Update、DeleteW 这些方法也一样
// 这里的方法会说出来：NotExist 为 true，Cause 是 gorm.ErrRecordNotFound
//
// MySQL 的更新默认数的是值有变化的行，写入跟原来一样的值，也会报成 NotExist
// 在 MySQL 的 DSN 里加上 clientFoundRows=true，就按匹配到的行来数。PostgreSQL 和 SQLite 原本就按匹配到的行来数

// UpdateE works the same as Update, and reports NotExist when no row matches
//
// UpdateE 跟 Update 相同，没有匹配到任何行时报告 NotExist
func (repo *GormRepo[MOD, CLS]) UpdateE(where func(db *gorm.DB, cls CLS) *gorm.DB, newValue func(cls CLS) (string, any)) *ErrorOrNotExist {
	return checkAffected(repo.Gorm().Update(where, newValue))
}

// UpdatesE works the same as Updates, and reports NotExist when no row matches
//
// UpdatesE 跟 Updates 相同，没有匹配到任何行时报告 NotExist
func (repo *GormRepo[MOD, CLS]) UpdatesE(where func(db *gorm.DB, cls CLS) *gorm.DB, newValues func(cls CLS) map[string]any) *ErrorOrNotExist {
	values := newValues(repo.cls)
	return checkUpdated(repo.Gorm().Updates(where, func(cls CLS) map[string]any {
		return values
	}), len(values))
}

// UpdatesME works the same as UpdatesM, and reports NotExist when no row matches
//
// UpdatesME 跟 UpdatesM 相同，没有匹配到任何行时报告 NotExist
func (repo *GormRepo[MOD, CLS]) UpdatesME(where func(db *gorm.DB, cls CLS) *gorm.DB, newValues func(cls CLS) gormcnm.ColumnValueMap) *ErrorOrNotExist {
	return repo.UpdatesE(where, func(cls CLS) map[string]any {
		return newValues(cls).AsMap()
	})
}

// UpdatesOE works the same as UpdatesO, and reports NotExist when the object is not in the table
//
// UpdatesOE 跟 UpdatesO 相同，表里没有这个对象时报告 NotExist
func (repo *GormRepo[MOD, CLS]) UpdatesOE(object *MOD, newValues func(cls CLS) gormcnm.ColumnValueMap) *ErrorOrNotExist {
	values := newValues(repo.cls)
	return checkUpdated(repo.Gorm().UpdatesO(object, func(cls CLS) gormcnm.ColumnValueMap {
		return values
	}), len(values))
}

// UpdatesOWE works the same as UpdatesOW, and reports NotExist when the object is not in the table, and when it does not meet the where condition
//
// UpdatesOWE 跟 UpdatesOW 相同，表里没有这个对象，或者它不符合 where 条件时，报告 NotExist
func (repo *GormRepo[MOD, CLS]) UpdatesOWE(object *MOD, where func(db *gorm.DB, cls CLS) *gorm.DB, newValues func(cls CLS) gormcnm.ColumnValueMap) *ErrorOrNotExist {
	values := newValues(repo.cls)
	return checkUpdated(repo.Gorm().UpdatesOW(object, where, func(cls CLS) gormcnm.ColumnValueMap {
		return values
	}), len(values))
}

// DeleteE works the same as Delete, and reports NotExist when the record is not in the table
//
// DeleteE 跟 Delete 相同，表里没有这条记录时报告 NotExist
func (repo *GormRepo[MOD, CLS]) DeleteE(object *MOD) *ErrorOrNotExist {
	return checkAffected(repo.Gorm().Delete(object))
}

// DeleteWE works the same as DeleteW, and reports NotExist when no row matches
//
// DeleteWE 跟 DeleteW 相同，没有匹配到任何行时报告 NotExist
func (repo *GormRepo[MOD, CLS]) DeleteWE(where func(db *gorm.DB, cls CLS) *gorm.DB) *ErrorOrNotExist {
	return checkAffected(repo.Gorm().DeleteW(where))
}

// DeleteOWE works the same as DeleteOW, and reports NotExist when the record is not in the table, and when it does not meet the where condition
//
// DeleteOWE 跟 DeleteOW 相同，表里没有这条记录，或者它不符合 where 条件时，报告 NotExist
func (repo *GormRepo[MOD, CLS]) DeleteOWE(object *MOD, where func(db *gorm.DB, cls CLS) *gorm.DB) *ErrorOrNotExist {
	return checkAffected(repo.Gorm().DeleteOW(object, where))
}

// checkUpdated is checkAffected on updates that take a map of columns, count is the size of that map
// With a blank map GORM sends no UPDATE and affects zero rows, even when the row is in the table,
// so this case is reported with its own Cause and NotExist remains false. Structs with an UpdatedAt column do send one, and pass when a row matches
//
// checkUpdated 用在传一组列的更新上，作用跟 checkAffected 一样，count 是这组列的个数
// 一列都没有时，GORM 不发 UPDATE，影响的行数是零，哪怕记录就在表里，
// 所以这种情况单独报错，NotExist 为 false。带 UpdatedAt 列的模型仍会发 UPDATE，匹配到行时照常通过
func checkUpdated(result *gorm.DB, count int) *ErrorOrNotExist {
	if err := result.Error; err != nil {
		return NewErrorOrNotExist(err)
	}
	if result.RowsAffected == 0 && count == 0 {
		return NewErrorOrNotExist(errors.New("no columns to update, so no row was changed"))
	}
	return checkAffected(result)
}

// checkAffected gives the outcome of updates and deletes, zero affected rows become gorm.ErrRecordNotFound
// checkAffected 给出更新或删除的结果，影响零行时换成 gorm.ErrRecordNotFound
func checkAffected(result *gorm.DB) *ErrorOrNotExist {
	if err := result.Error; err != nil {
		return NewErrorOrNotExist(err)
	}
	if result.RowsAffected == 0 {
		return NewErrorOrNotExist(errors.WithStack(gorm.ErrRecordNotFound))
	}
	return nil
}
