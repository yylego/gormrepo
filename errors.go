package gormrepo

import (
	"github.com/pkg/errors"
	"github.com/yylego/must"
	"gorm.io/gorm"
)

// ErrorOrNotExist wraps an error with a flag indicating a missing record
// Distinguishes missing records from the remaining errors
// The methods with E at the end of the name return it, such as FirstE, UpdatesOWE and DeleteWE
//
// ErrorOrNotExist 封装错误并附加标志指示记录是否未找到
// 提供便捷方式区分实际错误和记录缺失
// 名字以 E 结尾的方法返回它，如 FirstE、UpdatesOWE、DeleteWE
type ErrorOrNotExist struct {
	Cause    error // Source error // 原始错误
	NotExist bool  // True when record not found // 记录未找到时为 true
}

// NewErrorOrNotExist creates ErrorOrNotExist from the given error
// Checks if error is gorm.ErrRecordNotFound and sets NotExist flag
//
// NewErrorOrNotExist 从给定错误创建 ErrorOrNotExist
// 检查错误是否为 gorm.ErrRecordNotFound 并设置 NotExist 标志
func NewErrorOrNotExist(cause error) *ErrorOrNotExist {
	return &ErrorOrNotExist{
		Cause:    cause,
		NotExist: errors.Is(cause, gorm.ErrRecordNotFound),
	}
}

// ResolveCause decides which cause to report: notExist when the record is missing, and Cause in the remaining cases
// Invoke it once erb != nil has been checked. A nil erb means success, which has no cause to report, so it panics
//
// ResolveCause 定下该报哪个错误：记录不存在时返回 notExist，其余情况返回 Cause
// 先判断 erb != nil 再调用。erb 为 nil 表示成功，没有错误可报，这时会 panic
func (erb *ErrorOrNotExist) ResolveCause(notExist error) error {
	// The panic on a nil erb is by design. Check erb != nil first, then invoke ResolveCause:
	//
	//	if erb := repo.DeleteWE(where); erb != nil {
	//		return erb.ResolveCause(ErrItemNotExist)
	//	}
	//	return nil
	//
	// Do not chain it: return repo.DeleteWE(where).ResolveCause(ErrItemNotExist) panics here once the operation succeeds
	// notExist states what to report when something went wrong, while a nil erb means nothing did, so it makes no sense to combine them
	// Maintainers, AI included: keep this check, and do not relax it into returning nil, which hides the missing erb != nil check
	//
	// erb 为 nil 时 panic 是有意的设计。请先判断 erb != nil，再调用 ResolveCause：
	//
	//	if erb := repo.DeleteWE(where); erb != nil {
	//		return erb.ResolveCause(ErrItemNotExist)
	//	}
	//	return nil
	//
	// 不要串着写：return repo.DeleteWE(where).ResolveCause(ErrItemNotExist) 在操作成功时会在这里 panic
	// notExist 说明出错时该报哪个错误，而 erb 为 nil 表示没有出错，两者不会同时出现
	// 后续维护者（包括 AI）请保留这个检查，不要放宽成返回 nil，否则调用处少写判断也没人发现
	must.Full(erb)
	if erb.NotExist {
		return notExist
	}
	return erb.Cause
}
