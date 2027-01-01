package gormrepo_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/yylego/gormcnm"
	"github.com/yylego/gormrepo"
	"github.com/yylego/gormrepo/internal/models"
	"github.com/yylego/gormrepo/internal/tests"
	"github.com/yylego/must"
	"github.com/yylego/neatjson/neatjsons"
	"github.com/yylego/rese"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// TestNewGormWrap tests NewGormWrap, which binds the db and the columns and returns *gorm.DB as GORM does
// TestNewGormWrap 测试 NewGormWrap，它绑定数据库连接和列定义，跟 GORM 一样返回 *gorm.DB
func TestNewGormWrap(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)
	require.NoError(t, db.Create(&models.Account{
		Username: "outside",
	}).Error)

	wrap := gormrepo.NewGormWrap(gormrepo.Use(db.Where("username LIKE ?", "demo-%"), &models.Account{}))
	var accounts []*models.Account
	require.NoError(t, wrap.Find(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq("demo-1-username"))
	}, &accounts).Error)
	require.Len(t, accounts, 1)
	require.Equal(t, "demo-1-username", accounts[0].Username)

	require.NoError(t, wrap.Find(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq("demo-2-username"))
	}, &accounts).Error)
	require.Len(t, accounts, 1)
	require.Equal(t, "demo-2-nickname", accounts[0].Nickname)
	require.NoError(t, wrap.Find(func(db *gorm.DB, _ *models.AccountColumns) *gorm.DB {
		return db
	}, &accounts).Error)
	require.Len(t, accounts, 2)
}

func TestGormWrap_First(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormWrap(gormrepo.Umc(db, &models.Account{}))

	t.Run("case-1", func(t *testing.T) {
		var account models.Account
		require.NoError(t, repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq("demo-1-username"))
		}, &account).Error)
		require.Equal(t, "demo-1-nickname", account.Nickname)
	})

	t.Run("case-2", func(t *testing.T) {
		var account models.Account
		require.NoError(t, repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq("demo-2-username"))
		}, &account).Error)
		require.Equal(t, "demo-2-nickname", account.Nickname)
	})
}

func TestGormWrap_Where(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormWrap(gormrepo.Umc(db, &models.Account{}))

	dbx := repo.Where(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq("demo-1-username"))
	})
	var account models.Account
	require.NoError(t, dbx.First(&account).Error)
	require.Equal(t, "demo-1-nickname", account.Nickname)
}

func TestGormWrap_Find(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormWrap(gormrepo.Use(db, &models.Account{}))

	var accounts []*models.Account
	require.NoError(t, repo.Find(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Like("demo-%-username")).Order(cls.Username.Asc())
	}, &accounts).Error)
	require.Len(t, accounts, 2)
	require.Equal(t, "demo-1-username", accounts[0].Username)
	require.Equal(t, "demo-2-username", accounts[1].Username)
	t.Log(neatjsons.S(accounts))
}

func TestGormWrap_Update(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	must.Done(db.AutoMigrate(&models.Account{}))

	username := uuid.New().String()
	require.NoError(t, db.Save(newAccount(username)).Error)

	repo := gormrepo.NewGormWrap(gormrepo.Use(db, &models.Account{}))

	newNickname := uuid.New().String()
	require.NoError(t, repo.Update(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq(username))
	}, func(cls *models.AccountColumns) (string, any) {
		return cls.Nickname.Kv(newNickname)
	}).Error)

	var res models.Account
	require.NoError(t, repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq(username))
	}, &res).Error)
	require.Equal(t, newNickname, res.Nickname)
}

func TestGormWrap_Updates(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	must.Done(db.AutoMigrate(&models.Account{}))

	username := uuid.New().String()
	require.NoError(t, db.Save(newAccount(username)).Error)

	repo := gormrepo.NewGormWrap(gormrepo.Use(db, &models.Account{}))

	newNickname := uuid.New().String()
	newPassword := uuid.New().String()
	require.NoError(t, repo.Updates(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq(username))
	}, func(cls *models.AccountColumns) map[string]any {
		return cls.
			Kw(cls.Nickname.Kv(newNickname)).
			Kw(cls.Password.Kv(newPassword)).
			AsMap() // Convert to map[string]any // 转换为 map[string]any 类型
	}).Error)

	var res models.Account
	require.NoError(t, repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq(username))
	}, &res).Error)
	require.Equal(t, newNickname, res.Nickname)
	require.Equal(t, newPassword, res.Password)
}

// TestGormWrap_UpdatesM tests updates accepting ColumnValueMap without explicit AsMap()
// TestGormWrap_UpdatesM 测试流畅的 API，无需调用 AsMap()
func TestGormWrap_UpdatesM(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	must.Done(db.AutoMigrate(&models.Account{}))

	username := uuid.New().String()
	require.NoError(t, db.Save(newAccount(username)).Error)

	repo := gormrepo.NewGormWrap(gormrepo.Use(db, &models.Account{}))

	newNickname := uuid.New().String()
	newPassword := uuid.New().String()
	require.NoError(t, repo.UpdatesM(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq(username))
	}, func(cls *models.AccountColumns) gormcnm.ColumnValueMap {
		return cls.
			Kw(cls.Nickname.Kv(newNickname)).
			Kw(cls.Password.Kv(newPassword))
		// No AsMap() needed! // 不需要 AsMap()！
	}).Error)

	var res models.Account
	require.NoError(t, repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq(username))
	}, &res).Error)
	require.Equal(t, newNickname, res.Nickname)
	require.Equal(t, newPassword, res.Password)
}

// TestGormWrap_UpdatesO tests update using the object ID as condition
// O = Object, updates the record that has the object's ID
//
// TestGormWrap_UpdatesO 测试使用 object 主键作为条件的更新
// O = Object，通过 object 的主键定位要更新的记录
func TestGormWrap_UpdatesO(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormWrap(gormrepo.Use(db, &models.Account{}))

		username := uuid.New().String()
		account := newAccount(username)
		require.NoError(t, repo.Create(account).Error)

		newNickname := uuid.New().String()
		newPassword := uuid.New().String()
		require.NoError(t, repo.UpdatesO(account, func(cls *models.AccountColumns) gormcnm.ColumnValueMap {
			return cls.
				Kw(cls.Nickname.Kv(newNickname)).
				Kw(cls.Password.Kv(newPassword))
		}).Error)

		var res models.Account
		require.NoError(t, repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		}, &res).Error)
		require.Equal(t, newNickname, res.Nickname)
		require.Equal(t, newPassword, res.Password)
	})
}

// TestGormWrap_UpdatesOW tests update using combined conditions: the object ID plus where clause
// O = Object, W = Where, the object ID and the where conditions both have to match
//
// TestGormWrap_UpdatesOW 测试使用组合条件的更新：object 主键加上 where 子句
// O = Object，W = Where，object 的主键和 where 条件都要符合
func TestGormWrap_UpdatesOW(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormWrap(gormrepo.Use(db, &models.Account{}))

		username := uuid.New().String()
		account := newAccount(username)
		require.NoError(t, repo.Create(account).Error)

		newNickname := uuid.New().String()
		newPassword := uuid.New().String()
		require.NoError(t, repo.UpdatesOW(account, func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		}, func(cls *models.AccountColumns) gormcnm.ColumnValueMap {
			return cls.
				Kw(cls.Nickname.Kv(newNickname)).
				Kw(cls.Password.Kv(newPassword))
		}).Error)

		var res models.Account
		require.NoError(t, repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		}, &res).Error)
		require.Equal(t, newNickname, res.Nickname)
		require.Equal(t, newPassword, res.Password)
	})
}

func TestGormWrap_Invoke(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	must.Done(db.AutoMigrate(&models.Account{}))

	username := uuid.New().String()
	require.NoError(t, db.Save(newAccount(username)).Error)

	repo := gormrepo.NewGormWrap(gormrepo.Use(db, &models.Account{}))

	newNickname := uuid.New().String()
	require.NoError(t, repo.Modeled().Invoke(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq(username)).Update(cls.Nickname.Kv(newNickname))
	}).Error)

	var account models.Account
	require.NoError(t, repo.Modeled().Invoke(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq(username)).First(&account)
	}).Error)
	require.Equal(t, newNickname, account.Nickname)
}

func TestGormWrap_Create(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormWrap(gormrepo.Use(db, &models.Account{}))

		username := uuid.New().String()
		account := newAccount(username)
		require.NoError(t, repo.Create(account).Error)
		require.NotZero(t, account.ID)

		var res models.Account
		require.NoError(t, repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		}, &res).Error)
		require.Equal(t, username, res.Username)
	})
}

// TestGormWrap_Creates tests batch insert of multiple records
// TestGormWrap_Creates 测试批量插入多条记录
func TestGormWrap_Creates(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormWrap(gormrepo.Use(db, &models.Account{}))

		accounts := []*models.Account{
			newAccount(uuid.New().String()),
			newAccount(uuid.New().String()),
			newAccount(uuid.New().String()),
		}
		require.NoError(t, repo.Creates(&accounts).Error)

		// Check that creation assigned IDs to the records
		// 验证每条记录都有已分配的 ID
		for _, account := range accounts {
			require.NotZero(t, account.ID)
		}

		// Check the three records exist in the database
		// 验证所有记录都存在于数据库中
		var count int64
		require.NoError(t, repo.Modeled().Where(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.In([]string{
				accounts[0].Username,
				accounts[1].Username,
				accounts[2].Username,
			}))
		}).Count(&count).Error)
		require.Equal(t, int64(3), count)
	})
}

// TestGormWrap_CreateInBatches tests inserts split into batches of a specified size
// TestGormWrap_CreateInBatches 测试按指定批次大小分批插入记录
func TestGormWrap_CreateInBatches(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormWrap(gormrepo.Use(db, &models.Account{}))

		// Create 10 accounts with batch size 3
		// 创建 10 条账户记录，每批 3 条
		accounts := make([]*models.Account, 10)
		for i := range 10 {
			accounts[i] = newAccount(uuid.New().String())
		}
		require.NoError(t, repo.CreateInBatches(accounts, 3).Error)

		// Check each batch's records received IDs
		// 验证每条记录都有已分配的 ID
		for _, account := range accounts {
			require.NotZero(t, account.ID)
		}

		// Check the database contains the ten inserted accounts
		// 验证所有记录都存在于数据库中
		usernames := make([]string, len(accounts))
		for i, account := range accounts {
			usernames[i] = account.Username
		}
		var count int64
		require.NoError(t, repo.Modeled().Where(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.In(usernames))
		}).Count(&count).Error)
		require.Equal(t, int64(10), count)
	})
}

func TestGormWrap_Save(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormWrap(gormrepo.Use(db, &models.Account{}))

		username := uuid.New().String()
		account := newAccount(username)
		require.NoError(t, repo.Save(account).Error)
		require.NotZero(t, account.ID)

		newNickname := uuid.New().String()
		account.Nickname = newNickname
		require.NoError(t, repo.Save(account).Error)

		var res models.Account
		require.NoError(t, repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		}, &res).Error)
		require.Equal(t, newNickname, res.Nickname)
	})
}

// TestGormWrap_Clauses_Saves_Returning tests Saves with OnConflict DoNothing and Returning
// The conflicting record gets skipped, the slice becomes the records that got saved
//
// TestGormWrap_Clauses_Saves_Returning 测试 Saves 搭配 OnConflict DoNothing 与 Returning
// 冲突的记录被跳过，切片变成实际保存的那几条记录
func TestGormWrap_Clauses_Saves_Returning(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormWrap(gormrepo.Use(db, &models.Account{}))

		existing := newAccount(uuid.New().String())
		require.NoError(t, repo.Create(existing).Error)

		username2 := uuid.New().String()
		accounts := []*models.Account{
			newAccount(existing.Username),
			newAccount(username2),
		}
		res := repo.Clauses(
			clause.OnConflict{
				DoNothing: true,
			},
			clause.Returning{},
		).Saves(&accounts)
		require.NoError(t, res.Error)
		require.Equal(t, int64(1), res.RowsAffected)

		require.Len(t, accounts, 1)
		require.Equal(t, username2, accounts[0].Username)
		require.NotZero(t, accounts[0].ID)
	})
}

// TestGormWrap_Saves tests creating records in a batch, then saving updated nicknames
// TestGormWrap_Saves 测试批量插入或更新多条记录
func TestGormWrap_Saves(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormWrap(gormrepo.Use(db, &models.Account{}))

		// First save - should create new records
		// 首次保存 - 创建新记录
		accounts := []*models.Account{
			newAccount(uuid.New().String()),
			newAccount(uuid.New().String()),
		}
		require.NoError(t, repo.Saves(&accounts).Error)

		for _, account := range accounts {
			require.NotZero(t, account.ID)
		}

		// Update nicknames and save again - should update existing records
		// 修改 nickname 并再次保存 - 更新现有记录
		newNickname0 := uuid.New().String()
		newNickname1 := uuid.New().String()
		accounts[0].Nickname = newNickname0
		accounts[1].Nickname = newNickname1
		require.NoError(t, repo.Saves(&accounts).Error)

		// Check that saving changed both nicknames
		// 验证更新
		var res0 models.Account
		require.NoError(t, repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.ID.Eq(accounts[0].ID))
		}, &res0).Error)
		require.Equal(t, newNickname0, res0.Nickname)

		var res1 models.Account
		require.NoError(t, repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.ID.Eq(accounts[1].ID))
		}, &res1).Error)
		require.Equal(t, newNickname1, res1.Nickname)
	})
}

func TestGormWrap_Delete(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormWrap(gormrepo.Use(db, &models.Account{}))

		username := uuid.New().String()
		account := newAccount(username)
		require.NoError(t, repo.Create(account).Error)

		require.NoError(t, repo.Delete(account).Error)

		var count int64
		require.NoError(t, repo.Modeled().Where(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.ID.Eq(account.ID))
		}).Count(&count).Error)
		require.Equal(t, int64(0), count)
	})
}

func TestGormWrap_DeleteW(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormWrap(gormrepo.Use(db, &models.Account{}))

		username := uuid.New().String()
		account := newAccount(username)
		require.NoError(t, repo.Create(account).Error)

		require.NoError(t, repo.DeleteW(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		}).Error)

		var count int64
		require.NoError(t, repo.Modeled().Where(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		}).Count(&count).Error)
		require.Equal(t, int64(0), count)
	})
}

func TestGormWrap_DeleteOW(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormWrap(gormrepo.Use(db, &models.Account{}))

		username := uuid.New().String()
		account := newAccount(username)
		require.NoError(t, repo.Create(account).Error)

		require.NoError(t, repo.DeleteOW(account, func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		}).Error)

		var count int64
		require.NoError(t, repo.Modeled().Where(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.ID.Eq(account.ID))
		}).Count(&count).Error)
		require.Equal(t, int64(0), count)
	})
}

// TestGormWrap_CombinedOr tests UpdatesOW and DeleteOW with OR conditions written with Qx
// TestGormWrap_CombinedOr 测试 UpdatesOW 和 DeleteOW 里用 Qx 写“或者”条件
func TestGormWrap_CombinedOr(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	wrap := gormrepo.NewGormWrap(gormrepo.Use(db, &models.Account{}))
	var demo1 models.Account
	require.NoError(t, wrap.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq("demo-1-username"))
	}, &demo1).Error)

	t.Run("case-1", func(t *testing.T) {
		result := wrap.UpdatesOW(&demo1, func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Scopes(gormcnm.Qx(cls.Username.Eq("demo-2-username")).OR(gormcnm.Qx(cls.Username.Eq("demo-1-username"))).Scope())
		}, func(cls *models.AccountColumns) gormcnm.ColumnValueMap {
			return cls.Kw(cls.Nickname.Kv("changed"))
		})
		require.NoError(t, result.Error)
		require.Equal(t, int64(1), result.RowsAffected)
	})

	t.Run("case-2", func(t *testing.T) {
		result := wrap.DeleteOW(&demo1, func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Scopes(gormcnm.Qx(cls.Username.Eq("demo-2-username")).OR(gormcnm.Qx(cls.Username.Eq("demo-1-username"))).Scope())
		})
		require.NoError(t, result.Error)
		require.Equal(t, int64(1), result.RowsAffected)
	})
}

// TestGormWrap_PrimaryKeyRequired tests the guard against changing rows by the where conditions alone when the object has no ID
// This checks the guard and is not a usage sample: in practice pass an object with its ID set, see TestGormWrap_UpdatesOW
//
// TestGormWrap_PrimaryKeyRequired 测试对象没有 ID 时的保护措施：返回错误，不会只凭 where 条件去更新和删除
// 这里检查的是保护措施，不是用法示例：实际使用时传带 ID 的对象，写法见 TestGormWrap_UpdatesOW
func TestGormWrap_PrimaryKeyRequired(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	wrap := gormrepo.NewGormWrap(gormrepo.Use(db, &models.Account{}))

	t.Run("case-1", func(t *testing.T) {
		result := wrap.UpdatesOW(&models.Account{}, func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq("demo-1-username"))
		}, func(cls *models.AccountColumns) gormcnm.ColumnValueMap {
			return cls.Kw(cls.Nickname.Kv("changed"))
		})
		require.ErrorIs(t, result.Error, gorm.ErrPrimaryKeyRequired)
		require.Equal(t, int64(0), result.RowsAffected)
	})

	t.Run("case-2", func(t *testing.T) {
		result := wrap.DeleteOW(&models.Account{}, func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq("demo-1-username"))
		})
		require.ErrorIs(t, result.Error, gorm.ErrPrimaryKeyRequired)
		require.Equal(t, int64(0), result.RowsAffected)
	})
}

func TestGormWrap_Unscoped(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		wrap := gormrepo.NewGormWrap(gormrepo.Use(db, &models.Account{}))

		username := uuid.New().String()
		account := newAccount(username)
		require.NoError(t, wrap.Create(account).Error)

		// soft delete
		require.NoError(t, wrap.DeleteW(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		}).Error)

		// default scope: not visible
		var count int64
		require.NoError(t, wrap.Modeled().Where(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		}).Count(&count).Error)
		require.Equal(t, int64(0), count)

		// unscoped: visible (soft-deleted)
		require.NoError(t, wrap.Unscoped().Modeled().Where(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		}).Count(&count).Error)
		require.Equal(t, int64(1), count)

		// unscoped hard delete
		require.NoError(t, wrap.Unscoped().DeleteW(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		}).Error)

		// unscoped: now gone
		require.NoError(t, wrap.Unscoped().Modeled().Where(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		}).Count(&count).Error)
		require.Equal(t, int64(0), count)
	})
}

// TestGormWrap_Clauses tests upserts configured with Clauses
// TestGormWrap_Clauses 测试 Clauses 方法的 upsert 操作
func TestGormWrap_Clauses(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormWrap(gormrepo.Use(db, &models.Account{}))

		// First create
		// 首次创建
		account1 := &models.Account{
			Username: uuid.New().String(),
			Password: uuid.New().String(),
			Nickname: uuid.New().String(),
		}
		require.NoError(t, repo.Create(account1).Error)
		require.NotZero(t, account1.ID)

		// Upsert with Clauses - should update nickname
		// 使用 Clauses 进行 upsert - 更新 nickname
		account2 := &models.Account{
			Username: account1.Username,
			Password: uuid.New().String(),
			Nickname: uuid.New().String(),
		}
		cls := account2.Columns()
		require.NoError(t, repo.Clauses(clause.OnConflict{
			Columns: []clause.Column{{
				Name: cls.Username.Name(),
			}},
			DoUpdates: clause.AssignmentColumns([]string{cls.Nickname.Name()}),
		}).Create(account2).Error)

		// Check the conflict update set the nickname
		// 验证 nickname 已被更新
		var res models.Account
		require.NoError(t, repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(account1.Username))
		}, &res).Error)
		require.Equal(t, account2.Username, res.Username)
		require.Equal(t, account2.Nickname, res.Nickname)
		require.Equal(t, account1.Password, res.Password)
	})
}

// TestGormWrap_Clause tests type-safe upserts with Clause
// TestGormWrap_Clause 测试 Clause 方法的类型安全 upsert 操作
func TestGormWrap_Clause(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormWrap(gormrepo.Use(db, &models.Account{}))

		// First create
		// 首次创建
		account1 := &models.Account{
			Username: uuid.New().String(),
			Password: uuid.New().String(),
			Nickname: uuid.New().String(),
		}
		require.NoError(t, repo.Create(account1).Error)
		require.NotZero(t, account1.ID)

		// Upsert with Clause - type-safe column names
		// 使用 Clause 进行 upsert - 类型安全的列名
		account2 := &models.Account{
			Username: account1.Username,
			Password: uuid.New().String(),
			Nickname: uuid.New().String(),
		}
		require.NoError(t, repo.Clause(func(cls *models.AccountColumns) clause.Expression {
			return clause.OnConflict{
				Columns: []clause.Column{{
					Name: cls.Username.Name(),
				}},
				DoUpdates: clause.AssignmentColumns([]string{cls.Nickname.Name()}),
			}
		}).Create(account2).Error)

		// Check the nickname resulting from Clause
		// 验证 nickname 已被更新
		var res models.Account
		require.NoError(t, repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(account1.Username))
		}, &res).Error)
		require.Equal(t, account2.Username, res.Username)
		require.Equal(t, account2.Nickname, res.Nickname)
		require.Equal(t, account1.Password, res.Password)
	})
}

// TestGormWrap_Clauses_Creates_Returning tests Creates with OnConflict DoNothing and Returning
// The conflicting record gets skipped, the slice becomes the records that got inserted
//
// TestGormWrap_Clauses_Creates_Returning 测试 Creates 搭配 OnConflict DoNothing 与 Returning
// 冲突的记录被跳过，切片变成实际插入的那几条记录
func TestGormWrap_Clauses_Creates_Returning(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormWrap(gormrepo.Use(db, &models.Account{}))

		existing := newAccount(uuid.New().String())
		require.NoError(t, repo.Create(existing).Error)

		username2 := uuid.New().String()
		username3 := uuid.New().String()
		accounts := []*models.Account{
			newAccount(existing.Username),
			newAccount(username2),
			newAccount(username3),
		}
		res := repo.Clauses(
			clause.OnConflict{
				DoNothing: true,
			},
			clause.Returning{},
		).Creates(&accounts)
		require.NoError(t, res.Error)
		require.Equal(t, int64(2), res.RowsAffected)

		require.Len(t, accounts, 2)
		require.Equal(t, username2, accounts[0].Username)
		require.Equal(t, username3, accounts[1].Username)
		require.NotZero(t, accounts[0].ID)
		require.NotZero(t, accounts[1].ID)
	})
}

// TestGormWrap_Clause_Creates tests Clause and Creates in batch upserts
// TestGormWrap_Clause_Creates 测试 Clause + Creates 的批量 upsert 操作
func TestGormWrap_Clause_Creates(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormWrap(gormrepo.Use(db, &models.Account{}))

		// Prepare nicknames
		// 准备 nicknames
		preNick1 := uuid.New().String()
		preNick2 := uuid.New().String()
		preNick3 := uuid.New().String()

		// First create some accounts
		// 首先创建一些账户记录
		accounts := []*models.Account{
			{
				Username: uuid.New().String(),
				Password: uuid.New().String(),
				Nickname: preNick1,
			},
			{
				Username: uuid.New().String(),
				Password: uuid.New().String(),
				Nickname: preNick2,
			},
			{
				Username: uuid.New().String(),
				Password: uuid.New().String(),
				Nickname: preNick3,
			},
		}
		require.NoError(t, repo.Creates(&accounts).Error)

		newNick1 := uuid.New().String()
		newNick2 := uuid.New().String()
		newNick4 := uuid.New().String()

		// Batch upsert with Clause - update nicknames
		// 使用 Clause 进行批量 upsert - 更新 nicknames
		upsertAccounts := []*models.Account{
			{
				Username: accounts[0].Username,
				Password: uuid.New().String(),
				Nickname: newNick1,
			},
			{
				Username: accounts[1].Username,
				Password: uuid.New().String(),
				Nickname: newNick2,
			},
			{
				Username: uuid.New().String(),
				Password: uuid.New().String(),
				Nickname: newNick4,
			},
		}
		require.NoError(t, repo.Clause(func(cls *models.AccountColumns) clause.Expression {
			return clause.OnConflict{
				Columns: []clause.Column{{
					Name: cls.Username.Name(),
				}},
				DoUpdates: clause.AssignmentColumns([]string{cls.Nickname.Name()}),
			}
		}).Creates(&upsertAccounts).Error)

		// Check the records updated in this batch
		// 验证更新结果
		var res1 models.Account
		require.NoError(t, repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(accounts[0].Username))
		}, &res1).Error)
		require.Equal(t, newNick1, res1.Nickname)
		require.Equal(t, accounts[0].Password, res1.Password)

		var res2 models.Account
		require.NoError(t, repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(accounts[1].Username))
		}, &res2).Error)
		require.Equal(t, newNick2, res2.Nickname)

		// Check the account added in this batch
		// 验证新插入的记录
		var res4 models.Account
		require.NoError(t, repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(upsertAccounts[2].Username))
		}, &res4).Error)
		require.Equal(t, newNick4, res4.Nickname)

		// Check the account outside the upsert batch keeps its nickname
		// 验证原始账户未受影响
		var res3 models.Account
		require.NoError(t, repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(accounts[2].Username))
		}, &res3).Error)
		require.Equal(t, preNick3, res3.Nickname)
	})
}

// TestGormWrap_DerivedWrapReuse tests a wrap from Modeled / Unscoped / Clauses can be saved and reused,
// each use starts clean and does not take the conditions of the previous use
//
// TestGormWrap_DerivedWrapReuse 测试 Modeled / Unscoped / Clauses 得到的 wrap 可以存下来多次调用，
// 每次调用都是干净的，不会带上前一次调用的条件
func TestGormWrap_DerivedWrapReuse(t *testing.T) {
	db := tests.NewMemDB(t)
	createDemoAccounts(t, db)

	wrap := gormrepo.NewGormWrap(gormrepo.Use(db, &models.Account{}))

	demo1 := func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq("demo-1-username"))
	}
	demo2 := func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq("demo-2-username"))
	}

	t.Run("case-1", func(t *testing.T) {
		modeled := wrap.Modeled()
		var account1, account2 models.Account
		require.NoError(t, modeled.First(demo1, &account1).Error)
		require.Equal(t, "demo-1-username", account1.Username)
		require.NoError(t, modeled.First(demo2, &account2).Error)
		require.Equal(t, "demo-2-username", account2.Username)
	})

	t.Run("case-2", func(t *testing.T) {
		unscoped := wrap.Unscoped()
		var account1, account2 models.Account
		require.NoError(t, unscoped.First(demo1, &account1).Error)
		require.Equal(t, "demo-1-username", account1.Username)
		require.NoError(t, unscoped.First(demo2, &account2).Error)
		require.Equal(t, "demo-2-username", account2.Username)
	})

	t.Run("case-3", func(t *testing.T) {
		locking := wrap.Clauses(clause.Locking{
			Strength: clause.LockingStrengthUpdate,
		})
		var account1, account2 models.Account
		require.NoError(t, locking.First(demo1, &account1).Error)
		require.Equal(t, "demo-1-username", account1.Username)
		require.NoError(t, locking.First(demo2, &account2).Error)
		require.Equal(t, "demo-2-username", account2.Username)
	})
}
