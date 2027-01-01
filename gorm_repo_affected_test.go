package gormrepo_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/gormcnm"
	"github.com/yylego/gormrepo"
	"github.com/yylego/gormrepo/internal/models"
	"github.com/yylego/gormrepo/internal/tests"
	"github.com/yylego/rese"
	"gorm.io/gorm"
)

// Each case writes to one record that is in the table, then to one that is not
// 每一段先写一条表里有的记录，再写一条表里没有的
func TestGormRepo_UpdateE(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

	existing, err := repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq("demo-1-username"))
	})
	require.NoError(t, err)
	missing := &models.Account{
		ID: 1001,
	}

	t.Run("case-1", func(t *testing.T) {
		require.Nil(t, repo.UpdateE(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq("demo-1-username"))
		}, func(cls *models.AccountColumns) (string, any) {
			return cls.Nickname.Kv("one")
		}))

		erb := repo.UpdateE(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq("missing"))
		}, func(cls *models.AccountColumns) (string, any) {
			return cls.Nickname.Kv("one")
		})
		require.NotNil(t, erb)
		require.True(t, erb.NotExist)
		require.ErrorIs(t, erb.Cause, gorm.ErrRecordNotFound)
	})

	t.Run("case-2", func(t *testing.T) {
		require.Nil(t, repo.UpdatesE(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq("demo-1-username"))
		}, func(cls *models.AccountColumns) map[string]any {
			return cls.Kw(cls.Nickname.Kv("two")).AsMap()
		}))

		erb := repo.UpdatesE(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq("missing"))
		}, func(cls *models.AccountColumns) map[string]any {
			return cls.Kw(cls.Nickname.Kv("two")).AsMap()
		})
		require.NotNil(t, erb)
		require.True(t, erb.NotExist)
	})

	t.Run("case-3", func(t *testing.T) {
		require.Nil(t, repo.UpdatesME(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq("demo-1-username"))
		}, func(cls *models.AccountColumns) gormcnm.ColumnValueMap {
			return cls.Kw(cls.Nickname.Kv("three"))
		}))

		erb := repo.UpdatesME(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq("missing"))
		}, func(cls *models.AccountColumns) gormcnm.ColumnValueMap {
			return cls.Kw(cls.Nickname.Kv("three"))
		})
		require.NotNil(t, erb)
		require.True(t, erb.NotExist)
	})

	t.Run("case-4", func(t *testing.T) {
		require.Nil(t, repo.UpdatesOE(existing, func(cls *models.AccountColumns) gormcnm.ColumnValueMap {
			return cls.Kw(cls.Nickname.Kv("four"))
		}))

		erb := repo.UpdatesOE(missing, func(cls *models.AccountColumns) gormcnm.ColumnValueMap {
			return cls.Kw(cls.Nickname.Kv("four"))
		})
		require.NotNil(t, erb)
		require.True(t, erb.NotExist)
	})

	// The record is in the table, while the second where condition does not match it
	// 记录在表里，但不符合第二个 where 条件
	t.Run("case-5", func(t *testing.T) {
		require.Nil(t, repo.UpdatesOWE(existing, func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Nickname.Eq("four"))
		}, func(cls *models.AccountColumns) gormcnm.ColumnValueMap {
			return cls.Kw(cls.Nickname.Kv("five"))
		}))

		erb := repo.UpdatesOWE(existing, func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Nickname.Eq("four"))
		}, func(cls *models.AccountColumns) gormcnm.ColumnValueMap {
			return cls.Kw(cls.Nickname.Kv("five"))
		})
		require.NotNil(t, erb)
		require.True(t, erb.NotExist)
	})
}

// Each case deletes a record, then deletes it once more
// 每一段删除一条记录，再删一次
func TestGormRepo_DeleteE(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)

	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))
	require.NoError(t, db.AutoMigrate(&models.Account{}))

	t.Run("case-1", func(t *testing.T) {
		account := newAccount("demo-1")
		require.NoError(t, repo.Create(account))

		require.Nil(t, repo.DeleteE(account))
		erb := repo.DeleteE(account)
		require.NotNil(t, erb)
		require.True(t, erb.NotExist)
		require.ErrorIs(t, erb.Cause, gorm.ErrRecordNotFound)
	})

	t.Run("case-2", func(t *testing.T) {
		require.NoError(t, repo.Create(newAccount("demo-2")))

		require.Nil(t, repo.DeleteWE(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq("demo-2"))
		}))
		erb := repo.DeleteWE(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq("demo-2"))
		})
		require.NotNil(t, erb)
		require.True(t, erb.NotExist)
	})

	t.Run("case-3", func(t *testing.T) {
		account := newAccount("demo-3")
		require.NoError(t, repo.Create(account))

		require.Nil(t, repo.DeleteOWE(account, func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq("demo-3"))
		}))
		erb := repo.DeleteOWE(account, func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq("demo-3"))
		})
		require.NotNil(t, erb)
		require.True(t, erb.NotExist)
	})
}
