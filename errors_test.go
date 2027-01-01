package gormrepo

import (
	"testing"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// TestNewErrorOrNotExist tests ErrorOrNotExist creation and ErrRecordNotFound detection
// TestNewErrorOrNotExist 测试 ErrorOrNotExist 创建和 ErrRecordNotFound 检测
func TestNewErrorOrNotExist(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		erb := NewErrorOrNotExist(errors.New("wrong"))
		require.NotErrorIs(t, erb.Cause, gorm.ErrRecordNotFound)
		require.False(t, erb.NotExist)
	})

	t.Run("case-2", func(t *testing.T) {
		erb := NewErrorOrNotExist(gorm.ErrRecordNotFound)
		require.ErrorIs(t, erb.Cause, gorm.ErrRecordNotFound)
		require.True(t, erb.NotExist)
	})
}

// TestErrorOrNotExist_ResolveCause checks a missing record gives the application error, and the rest come back as they are
// TestErrorOrNotExist_ResolveCause 检查记录不存在时给出业务错误，其余错误原样返回
func TestErrorOrNotExist_ResolveCause(t *testing.T) {
	articleNotFound := errors.New("article not found")

	require.Equal(t, articleNotFound, NewErrorOrNotExist(gorm.ErrRecordNotFound).ResolveCause(articleNotFound))
	require.Equal(t, gorm.ErrInvalidTransaction, NewErrorOrNotExist(gorm.ErrInvalidTransaction).ResolveCause(articleNotFound))
}
