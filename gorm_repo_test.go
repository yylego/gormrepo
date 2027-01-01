package gormrepo_test

import (
	"database/sql"
	"slices"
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

// createDemoAccounts creates the accounts table with two demo accounts
// createDemoAccounts 建 accounts 表并插入两个演示账号
func createDemoAccounts(t *testing.T, db *gorm.DB) {
	require.NoError(t, db.AutoMigrate(&models.Account{}))
	require.NoError(t, db.Create([]*models.Account{
		{
			Username: "demo-1-username",
			Password: "demo-1-password",
			Nickname: "demo-1-nickname",
		},
		{
			Username: "demo-2-username",
			Password: "demo-2-password",
			Nickname: "demo-2-nickname",
		},
	}).Error)
}

// TestNewGormRepo tests NewGormRepo, which binds the db and the columns in one repo
// TestNewGormRepo 测试 NewGormRepo，它把数据库连接和列定义绑在一个 repo 里
func TestNewGormRepo(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)
	require.NoError(t, db.Create(&models.Account{
		Username: "outside",
	}).Error)

	repo := gormrepo.NewGormRepo(gormrepo.Use(db.Where("username LIKE ?", "demo-%"), &models.Account{}))
	accounts, err := repo.Find(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq("demo-1-username"))
	})
	require.NoError(t, err)
	require.Len(t, accounts, 1)
	require.Equal(t, "demo-1-username", accounts[0].Username)

	accounts, err = repo.Find(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq("demo-2-username"))
	})
	require.NoError(t, err)
	require.Len(t, accounts, 1)
	require.Equal(t, "demo-2-username", accounts[0].Username)

	accounts, err = repo.FindAll()
	require.NoError(t, err)
	require.Len(t, accounts, 2)
}

// TestGormRepo_First tests the First method to find a single record
// TestGormRepo_First 测试 First 方法查找单条记录
func TestGormRepo_First(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormRepo(gormrepo.Umc(db, &models.Account{}))

	t.Run("case-1", func(t *testing.T) {
		res, err := repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq("demo-1-username"))
		})
		require.NoError(t, err)
		require.Equal(t, "demo-1-nickname", res.Nickname)
	})

	t.Run("case-2", func(t *testing.T) {
		res, err := repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq("demo-2-username"))
		})
		require.NoError(t, err)
		require.Equal(t, "demo-2-nickname", res.Nickname)
	})
}

// TestGormRepo_FirstE tests the FirstE method with structured error handling
// TestGormRepo_FirstE 测试带结构化错误处理的 FirstE 方法
func TestGormRepo_FirstE(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormRepo(gormrepo.Umc(db, &models.Account{}))

	t.Run("case-1", func(t *testing.T) {
		res, erb := repo.FirstE(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq("demo-1-username"))
		})
		require.Nil(t, erb)
		require.Equal(t, "demo-1-nickname", res.Nickname)
	})

	t.Run("case-2", func(t *testing.T) {
		res, erb := repo.FirstE(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq("demo-x-username"))
		})
		require.NotNil(t, erb)
		require.ErrorIs(t, erb.Cause, gorm.ErrRecordNotFound)
		require.True(t, erb.NotExist)
		require.Nil(t, res)
	})
}

// TestGormRepo_Where tests custom conditions supplied through Where
// TestGormRepo_Where 测试 Where 方法应用自定义条件
func TestGormRepo_Where(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormRepo(gormrepo.Umc(db, &models.Account{}))

	t.Run("case-1", func(t *testing.T) {
		var nicknames []string
		dbx := repo.Where(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Model(&models.Account{}).
				Where(cls.Username.In([]string{"demo-1-username", "demo-2-username"})).
				Distinct(cls.Nickname.Name())
		})
		require.NoError(t, dbx.Find(&nicknames).Error)
		t.Log(nicknames)
		require.Len(t, nicknames, 2)
		slices.Sort(nicknames)
		require.Equal(t, []string{"demo-1-nickname", "demo-2-nickname"}, nicknames)
	})

	t.Run("case-2", func(t *testing.T) {
		var nickname string
		dbx := repo.Where(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Model(&models.Account{}).
				Select("MIN(" + cls.Nickname.Name() + ")").
				Where(cls.Username.In([]string{"demo-1-username", "demo-2-username"}))
		})
		require.NoError(t, dbx.First(&nickname).Error)
		t.Log(nickname)
		require.Equal(t, "demo-1-nickname", nickname)
	})
}

// TestGormRepo_Exist tests the Exist method to check record existence
// TestGormRepo_Exist 测试 Exist 方法检查记录是否存在
func TestGormRepo_Exist(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormRepo(gormrepo.Umc(db, &models.Account{}))

	t.Run("case-1", func(t *testing.T) {
		exist, err := repo.Exist(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq("demo-1-username"))
		})
		require.NoError(t, err)
		require.True(t, exist)
	})

	t.Run("case-2", func(t *testing.T) {
		exist, err := repo.Exist(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq("demo-x-username"))
		})
		require.NoError(t, err)
		require.False(t, exist)
	})

	t.Run("case-3", func(t *testing.T) {
		exist, err := repo.Exist(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Select(cls.Username.Name(), cls.ID.CountAs("member_count")).
				Group(cls.Username.Name()).Having(cls.ID.Count()+" > ?", 0)
		})
		require.NoError(t, err)
		require.True(t, exist)
	})
}

// TestGormRepo_SettingsKept checks Exist and FindWithPagingAndCount keep the settings on db in each SELECT
// GORM plugins read these settings in callbacks, e.g. dbresolver picks the database with them
//
// TestGormRepo_SettingsKept 验证 Exist 和 FindWithPagingAndCount 发出的每条查询都带着 db 上的设置
// GORM 插件在回调里读取这些设置，例如 dbresolver 靠它选择查哪个库
func TestGormRepo_SettingsKept(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	var values []any
	must.Done(db.Callback().Query().Before("gorm:query").Register("demo:settings", func(db *gorm.DB) {
		value, _ := db.Get("demo:option")
		values = append(values, value)
	}))
	must.Done(db.Callback().Row().Before("gorm:row").Register("demo:settings", func(db *gorm.DB) {
		value, _ := db.Get("demo:option")
		values = append(values, value)
	}))

	repo := gormrepo.NewGormRepo(gormrepo.Use(db.Set("demo:option", "abc"), &models.Account{}))

	t.Run("case-1", func(t *testing.T) {
		values = nil
		exist, err := repo.Exist(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq("demo-1-username"))
		})
		require.NoError(t, err)
		require.True(t, exist)
		require.Equal(t, []any{"abc", "abc"}, values) // the nested SELECT, then the one around it // 里层查询和外层查询
	})

	t.Run("case-2", func(t *testing.T) {
		values = nil
		accounts, count, err := repo.FindWithPagingAndCount(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db
		}, func(cls *models.AccountColumns) gormcnm.Ordering {
			return cls.ID.Ob("asc")
		}, func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Limit(1)
		})
		require.NoError(t, err)
		require.Len(t, accounts, 1)
		require.Equal(t, int64(2), count)
		require.Equal(t, []any{"abc", "abc", "abc"}, values) // the page, then the two SELECTs of the count // 当前页一条，计数两条
	})
}

// TestGormRepo_Find tests the Find method to retrieve multiple records
// TestGormRepo_Find 测试 Find 方法检索多条记录
func TestGormRepo_Find(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

	accounts, err := repo.Find(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Like("demo-%-username")).Order(cls.Username.Asc())
	})
	require.NoError(t, err)
	require.Len(t, accounts, 2)
	require.Equal(t, "demo-1-username", accounts[0].Username)
	require.Equal(t, "demo-2-username", accounts[1].Username)
	t.Log(neatjsons.S(accounts))
}

// TestGormRepo_FindAll tests that FindAll returns each record without a where function
// TestGormRepo_FindAll 测试 FindAll 不传 where 函数就能取回全部记录
func TestGormRepo_FindAll(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

	accounts, err := repo.FindAll()
	require.NoError(t, err)
	require.Len(t, accounts, 2)
}

// TestGormRepo_FindAllWithOrdering tests that FindAllWithOrdering returns each record in the given ordering
// TestGormRepo_FindAllWithOrdering 测试 FindAllWithOrdering 按指定排序取回全部记录
func TestGormRepo_FindAllWithOrdering(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

	accounts, err := repo.FindAllWithOrdering(func(cls *models.AccountColumns) gormcnm.Ordering {
		return cls.Username.Ob("desc")
	})
	require.NoError(t, err)
	require.Len(t, accounts, 2)
	require.Equal(t, "demo-2-username", accounts[0].Username)
	require.Equal(t, "demo-1-username", accounts[1].Username)
}

// TestGormRepo_FindWithOrdering tests the FindWithOrdering method with where condition and ordering
// TestGormRepo_FindWithOrdering 测试带 where 条件和排序的 FindWithOrdering 方法
func TestGormRepo_FindWithOrdering(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

	accounts, err := repo.FindWithOrdering(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Like("demo-%-username"))
	}, func(cls *models.AccountColumns) gormcnm.Ordering {
		return cls.Username.Ob("desc")
	})
	require.NoError(t, err)
	require.NotEmpty(t, accounts)
	require.Equal(t, "demo-2-username", accounts[0].Username)
	require.Equal(t, "demo-1-username", accounts[len(accounts)-1].Username)
	t.Log(neatjsons.S(accounts))
}

// TestGormRepo_FindN tests the FindN method to retrieve limited records
// TestGormRepo_FindN 测试 FindN 方法检索有限数量的记录
func TestGormRepo_FindN(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

	where := func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.In([]string{"demo-1-username", "demo-2-username"}))
	}
	order := func(cls *models.AccountColumns) gormcnm.Ordering {
		return cls.Username.Ob("desc")
	}
	accounts, err := repo.FindN(where, order, 1)
	require.NoError(t, err)
	require.Len(t, accounts, 1)
	require.Equal(t, "demo-2-username", accounts[0].Username) // Created second, comes first in desc // 后创建的在倒序里排第一
	accounts, err = repo.FindN(where, order, 0)
	require.NoError(t, err)
	require.Equal(t, []*models.Account{}, accounts)
	t.Log(neatjsons.S(accounts))
}

func TestGormRepo_FindPage(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

	accounts, err := repo.FindPage(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.In([]string{"demo-1-username", "demo-2-username"}))
	}, func(cls *models.AccountColumns) gormcnm.Ordering {
		return cls.Username.Ob("desc").Ob(cls.Nickname.Ob("asc"))
	}, &gormrepo.Pagination{
		Offset: 0,
		Limit:  2,
	})
	require.NoError(t, err)
	require.NotEmpty(t, accounts)
	require.Len(t, accounts, 2)
	require.Equal(t, "demo-2-username", accounts[0].Username)
	require.Equal(t, "demo-2-nickname", accounts[0].Nickname)
	require.Equal(t, "demo-1-username", accounts[1].Username)
	require.Equal(t, "demo-1-nickname", accounts[1].Nickname)
	t.Log(neatjsons.S(accounts))
}

// TestGormRepo_FindPageUnlimited checks Limit -1, which GORM treats as no limit
// TestGormRepo_FindPageUnlimited 验证 Limit 为 -1 时（GORM 视为不限条数）能正常返回全部记录
func TestGormRepo_FindPageUnlimited(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

	accounts, err := repo.FindPage(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.In([]string{"demo-1-username", "demo-2-username"}))
	}, func(cls *models.AccountColumns) gormcnm.Ordering {
		return cls.Username.Ob("asc")
	}, &gormrepo.Pagination{
		Offset: 0,
		Limit:  -1,
	})
	require.NoError(t, err)
	require.Len(t, accounts, 2)

	accounts, err = repo.FindN(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.In([]string{"demo-1-username", "demo-2-username"}))
	}, func(cls *models.AccountColumns) gormcnm.Ordering {
		return cls.Username.Ob("asc")
	}, -1)
	require.NoError(t, err)
	require.Len(t, accounts, 2)
}

// TestGormRepo_FindPageZeroLimit checks a Pagination with Limit left out gets an error, not a silent blank page
// TestGormRepo_FindPageZeroLimit 验证忘了填 Limit 的 Pagination 会报错，而不是悄悄返回空页
func TestGormRepo_FindPageZeroLimit(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

	_, err := repo.FindPage(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db
	}, func(cls *models.AccountColumns) gormcnm.Ordering {
		return cls.Username.Ob("asc")
	}, &gormrepo.Pagination{
		Offset: 0,
	})
	require.EqualError(t, err, "pagination limit is 0, which gives no rows, use -1 to get each row")

	_, _, err = repo.FindPageAndCount(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db
	}, func(cls *models.AccountColumns) gormcnm.Ordering {
		return cls.Username.Ob("asc")
	}, &gormrepo.Pagination{
		Offset: 0,
	})
	require.EqualError(t, err, "pagination limit is 0, which gives no rows, use -1 to get each row")
}

// TestGormRepo_FindPageAndCount tests pagination with a matching record count
// TestGormRepo_FindPageAndCount 测试带总数的分页搜索
func TestGormRepo_FindPageAndCount(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

	accounts, count, err := repo.FindPageAndCount(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.In([]string{"demo-1-username", "demo-2-username"}))
	}, func(cls *models.AccountColumns) gormcnm.Ordering {
		return cls.Username.Ob("asc")
	}, &gormrepo.Pagination{
		Offset: 1,
		Limit:  2,
	})
	require.NoError(t, err)
	require.NotEmpty(t, accounts)
	require.Len(t, accounts, 1)
	require.Equal(t, "demo-2-username", accounts[0].Username)
	require.Equal(t, "demo-2-nickname", accounts[0].Nickname)
	require.Equal(t, int64(2), count)
	t.Log(neatjsons.S(accounts))
}

// TestGormRepo_FindPageAndCountNullable counts rows when the selected column has NULL values.
// TestGormRepo_FindPageAndCountNullable 验证所选列有空值时仍按行计数。
func TestGormRepo_FindPageAndCountNullable(t *testing.T) {
	db := tests.NewMemDB(t)
	createDemoAccounts(t, db)
	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))
	accounts, count, err := repo.FindPageAndCount(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Select(cls.DeletedAt.Name())
	}, func(cls *models.AccountColumns) gormcnm.Ordering {
		return cls.ID.Ob("asc")
	}, &gormrepo.Pagination{
		Limit: 1,
	})
	require.NoError(t, err)
	require.Len(t, accounts, 1)
	require.Equal(t, int64(2), count)
}

// TestGormRepo_FindPageAndCountDistinct counts the distinct result rows.
// TestGormRepo_FindPageAndCountDistinct 验证按去重后的结果行计数。
func TestGormRepo_FindPageAndCountDistinct(t *testing.T) {
	db := tests.NewMemDB(t)
	createDemoAccounts(t, db)
	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))
	accounts, count, err := repo.FindPageAndCount(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Distinct(cls.DeletedAt.Name())
	}, func(cls *models.AccountColumns) gormcnm.Ordering {
		return cls.DeletedAt.Ob("asc")
	}, &gormrepo.Pagination{
		Limit: 1,
	})
	require.NoError(t, err)
	require.Len(t, accounts, 1)
	require.Equal(t, int64(1), count)
}

// TestGormRepo_FindPageAndCountGrouped checks pagination and the count of groups matching HAVING.
// TestGormRepo_FindPageAndCountGrouped 验证分页结果和符合 HAVING 条件的分组数。
func TestGormRepo_FindPageAndCountGrouped(t *testing.T) {
	db := tests.NewMemDB(t)
	createDemoAccounts(t, db)
	require.NoError(t, db.Create(&models.Account{
		Username: "excluded",
	}).Error)
	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))
	accounts, count, err := repo.FindPageAndCount(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Select(cls.Username.Name(), cls.ID.CountAs("member_count")).Where(cls.Username.In([]string{"demo-1-username", "demo-2-username"})).
			Group(cls.Username.Name()).Having(cls.ID.Count()+" > ?", 0)
	}, func(cls *models.AccountColumns) gormcnm.Ordering {
		return cls.Username.Ob("asc")
	}, &gormrepo.Pagination{
		Limit:  1,
		Offset: 0,
	})
	require.NoError(t, err)
	require.Equal(t, int64(2), count)
	require.Len(t, accounts, 1)
	require.Equal(t, "demo-1-username", accounts[0].Username)
}

// TestFindWithPagingAndCountWithScope pages through page.Scope() and checks the count ignores the page's offset.
// TestFindWithPagingAndCountWithScope 用 page.Scope() 分页，验证总数不受当前页偏移的影响。
func TestFindWithPagingAndCountWithScope(t *testing.T) {
	db := tests.NewMemDB(t)
	createDemoAccounts(t, db)
	require.NoError(t, db.Create(&models.Account{
		Username: "excluded",
	}).Error)
	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))
	where := func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.In([]string{"demo-1-username", "demo-2-username"}))
	}
	ordering := func(cls *models.AccountColumns) gormcnm.Ordering {
		return cls.Username.Ob("asc")
	}

	t.Run("case-1", func(t *testing.T) {
		page := &gormrepo.Pagination{
			Limit:  1,
			Offset: 1,
		}
		rows, count, err := repo.FindWithPagingAndCount(where, ordering, func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Scopes(page.Scope())
		})
		require.NoError(t, err)
		require.Equal(t, int64(2), count)
		require.Len(t, rows, 1)
		require.Equal(t, "demo-2-username", rows[0].Username)
	})

	t.Run("case-2", func(t *testing.T) {
		// The page past the last record is blank, and the count stays the same
		// 翻过最后一条记录的那一页是空的，总数不变
		page := &gormrepo.Pagination{
			Limit:  1,
			Offset: 2,
		}
		rows, count, err := repo.FindWithPagingAndCount(where, ordering, func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Scopes(page.Scope())
		})
		require.NoError(t, err)
		require.Equal(t, int64(2), count)
		require.Empty(t, rows)
	})
}

// TestGormRepo_FindWithPagingAndCount tests the FindWithPagingAndCount method with custom paging and count
// TestGormRepo_FindWithPagingAndCount 测试带自定义分页和计数的 FindWithPagingAndCount 方法
func TestGormRepo_FindWithPagingAndCount(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

	accounts, count, err := repo.FindWithPagingAndCount(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.In([]string{"demo-1-username", "demo-2-username"}))
	}, func(cls *models.AccountColumns) gormcnm.Ordering {
		return cls.Username.Ob("asc")
	}, func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Offset(1).Limit(2)
	})
	require.NoError(t, err)
	require.NotEmpty(t, accounts)
	require.Len(t, accounts, 1)
	require.Equal(t, "demo-2-username", accounts[0].Username)
	require.Equal(t, "demo-2-nickname", accounts[0].Nickname)
	require.Equal(t, int64(2), count)
	t.Log(neatjsons.S(accounts))
}

func TestGormRepo_Count(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

	count, err := repo.Count(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.In([]string{"demo-1-username", "demo-2-username"}))
	})
	require.NoError(t, err)
	require.Equal(t, int64(2), count)
}

func TestGormRepo_Pluck(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

	usernames, err := repo.Pluck(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.In([]string{"demo-1-username", "demo-2-username"})).Order(cls.Username.Asc())
	}, func(cls *models.AccountColumns) gormcnm.ColumnName[string] {
		return cls.Username
	})
	require.NoError(t, err)
	require.Equal(t, []string{"demo-1-username", "demo-2-username"}, usernames)

	ids, err := repo.Pluck(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq("demo-2-username"))
	}, func(cls *models.AccountColumns) gormcnm.ColumnName[uint] {
		return cls.ID
	})
	require.NoError(t, err)
	require.Len(t, ids, 1)
	require.NotZero(t, ids[0])
}

func TestGormRepo_Scan(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

	type accountInfo struct {
		Username string
		Nickname string
	}

	infos, err := repo.Scan[accountInfo](func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Select(cls.Username.Name(), cls.Nickname.Name()).
			Where(cls.Username.In([]string{"demo-1-username", "demo-2-username"})).
			Order(cls.Username.Desc())
	})
	require.NoError(t, err)
	require.Equal(t, []accountInfo{
		{
			Username: "demo-2-username",
			Nickname: "demo-2-nickname",
		},
		{
			Username: "demo-1-username",
			Nickname: "demo-1-nickname",
		},
	}, infos)
}

func TestGormRepo_ScanList(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

	infos, err := repo.ScanList[models.AccountInfo](func(db *gorm.DB, cls *models.AccountColumns, res *models.AccountInfoColumns) *gorm.DB {
		return db.Select(res.Merge(
			cls.Username.AsName(res.LoginName),
			cls.Nickname.AsName(res.ShowName),
		)).
			Where(cls.Username.In([]string{"demo-1-username", "demo-2-username"})).
			Order(res.LoginName.Desc())
	})
	require.NoError(t, err)
	require.Equal(t, []models.AccountInfo{
		{
			LoginName: "demo-2-username",
			ShowName:  "demo-2-nickname",
		},
		{
			LoginName: "demo-1-username",
			ShowName:  "demo-1-nickname",
		},
	}, infos)
}

func TestGormRepo_ScanItem(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

	t.Run("case-1", func(t *testing.T) {
		info, err := repo.ScanItem[models.AccountInfo](func(db *gorm.DB, cls *models.AccountColumns, res *models.AccountInfoColumns) *gorm.DB {
			return db.Select(res.Merge(
				cls.Username.AsName(res.LoginName),
				cls.Nickname.AsName(res.ShowName),
			)).Where(cls.Username.Eq("demo-2-username"))
		})
		require.NoError(t, err)
		require.Equal(t, models.AccountInfo{
			LoginName: "demo-2-username",
			ShowName:  "demo-2-nickname",
		}, info)
	})

	t.Run("case-2", func(t *testing.T) {
		// No account has this username
		// 没有账号叫这个用户名
		info, err := repo.ScanItem[models.AccountInfo](func(db *gorm.DB, cls *models.AccountColumns, res *models.AccountInfoColumns) *gorm.DB {
			return db.Select(res.Merge(
				cls.Username.AsName(res.LoginName),
				cls.Nickname.AsName(res.ShowName),
			)).Where(cls.Username.Eq("missing-username"))
		})
		require.EqualError(t, err, "scan one: got 0 rows, want 1")
		require.Equal(t, models.AccountInfo{}, info)
	})

	t.Run("case-3", func(t *testing.T) {
		// The pattern matches two accounts
		// 这个模式匹配到两个账号
		info, err := repo.ScanItem[models.AccountInfo](func(db *gorm.DB, cls *models.AccountColumns, res *models.AccountInfoColumns) *gorm.DB {
			return db.Select(res.Merge(
				cls.Username.AsName(res.LoginName),
				cls.Nickname.AsName(res.ShowName),
			)).Where(cls.Username.Like("demo-%-username"))
		})
		require.EqualError(t, err, "scan one: got 2 rows, want 1")
		require.Equal(t, models.AccountInfo{}, info)
	})
}

// TestGormRepo_ScanOne tests scanning one aggregate value, and the faults on zero rows and on two rows
// TestGormRepo_ScanOne 测试查一个聚合值，以及查不到行、查出两行时报错
func TestGormRepo_ScanOne(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

	t.Run("case-1", func(t *testing.T) {
		nickname, err := repo.ScanOne[string](func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Select(cls.Nickname.COALESCE().Func("MAX", "''"))
		})
		require.NoError(t, err)
		require.Equal(t, "demo-2-nickname", nickname)
	})

	t.Run("case-2", func(t *testing.T) {
		// No account matches, and COALESCE gives the default
		// 没有匹配的账号，COALESCE 给出默认值
		nickname, err := repo.ScanOne[string](func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Select(cls.Nickname.COALESCE().Func("MAX", "''")).Where(cls.Username.Eq("missing-username"))
		})
		require.NoError(t, err)
		require.Equal(t, "", nickname)
	})

	t.Run("case-3", func(t *testing.T) {
		_, err := repo.ScanOne[string](func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Select(cls.Nickname.Name()).Where(cls.Username.Eq("missing-username"))
		})
		require.EqualError(t, err, "scan one: got 0 rows, want 1")
	})

	t.Run("case-4", func(t *testing.T) {
		_, err := repo.ScanOne[string](func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Select(cls.Nickname.Name())
		})
		require.EqualError(t, err, "scan one: got 2 rows, want 1")
	})

	t.Run("case-5", func(t *testing.T) {
		require.NoError(t, db.Create(&models.Account{
			Username: "extra",
		}).Error)
		nickname, err := repo.ScanOne[string](func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Select(cls.Nickname.Name()).Order(cls.ID.Asc()).Offset(1).Limit(1)
		})
		require.NoError(t, err)
		require.Equal(t, "demo-2-nickname", nickname)
	})

	t.Run("case-6", func(t *testing.T) {
		deletedAt, err := repo.ScanOne[sql.NullTime](func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Select(cls.DeletedAt.Name()).Where(cls.Username.Eq("demo-1-username"))
		})
		require.NoError(t, err)
		require.Equal(t, sql.NullTime{}, deletedAt)
	})
}

func TestGormRepo_Update(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	must.Done(db.AutoMigrate(&models.Account{}))

	username := uuid.New().String()
	require.NoError(t, db.Save(newAccount(username)).Error)

	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

	newNickname := uuid.New().String()
	require.NoError(t, repo.Update(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq(username))
	}, func(cls *models.AccountColumns) (string, any) {
		return cls.Nickname.Kv(newNickname)
	}))

	res, err := repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq(username))
	})
	require.NoError(t, err)
	require.Equal(t, newNickname, res.Nickname)
}

func TestGormRepo_Updates(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	must.Done(db.AutoMigrate(&models.Account{}))

	username := uuid.New().String()
	require.NoError(t, db.Save(newAccount(username)).Error)

	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

	newNickname := uuid.New().String()
	newPassword := uuid.New().String()
	require.NoError(t, repo.Updates(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq(username))
	}, func(cls *models.AccountColumns) map[string]any {
		return cls.
			Kw(cls.Nickname.Kv(newNickname)).
			Kw(cls.Password.Kv(newPassword)).
			AsMap() // Convert to map[string]any // 转换为 map[string]any 类型
	}))

	res, err := repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq(username))
	})
	require.NoError(t, err)
	require.Equal(t, newNickname, res.Nickname)
	require.Equal(t, newPassword, res.Password)
}

// TestGormRepo_UpdatesM tests updates without explicit AsMap() conversion
// TestGormRepo_UpdatesM 测试流畅的 API，无需调用 AsMap()
func TestGormRepo_UpdatesM(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	must.Done(db.AutoMigrate(&models.Account{}))

	username := uuid.New().String()
	require.NoError(t, db.Save(newAccount(username)).Error)

	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

	newNickname := uuid.New().String()
	newPassword := uuid.New().String()
	require.NoError(t, repo.UpdatesM(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq(username))
	}, func(cls *models.AccountColumns) gormcnm.ColumnValueMap {
		return cls.
			Kw(cls.Nickname.Kv(newNickname)).
			Kw(cls.Password.Kv(newPassword))
		// No AsMap() needed! // 不需要 AsMap()！
	}))

	res, err := repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq(username))
	})
	require.NoError(t, err)
	require.Equal(t, newNickname, res.Nickname)
	require.Equal(t, newPassword, res.Password)
}

// TestGormRepo_UpdatesO tests update using the object ID as condition
// O = Object, updates the record that has the object's ID
//
// TestGormRepo_UpdatesO 测试使用 object 主键作为条件的更新
// O = Object，通过 object 的主键定位要更新的记录
func TestGormRepo_UpdatesO(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

		username := uuid.New().String()
		account := newAccount(username)
		require.NoError(t, repo.Create(account))

		newNickname := uuid.New().String()
		newPassword := uuid.New().String()
		require.NoError(t, repo.UpdatesO(account, func(cls *models.AccountColumns) gormcnm.ColumnValueMap {
			return cls.
				Kw(cls.Nickname.Kv(newNickname)).
				Kw(cls.Password.Kv(newPassword))
		}))

		res, err := repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		})
		require.NoError(t, err)
		require.Equal(t, newNickname, res.Nickname)
		require.Equal(t, newPassword, res.Password)
	})
}

// TestGormRepo_UpdatesOW tests update using combined conditions: the object ID plus where clause
// O = Object, W = Where, the object ID and the where conditions both have to match
//
// TestGormRepo_UpdatesOW 测试使用组合条件的更新：object 主键加上 where 子句
// O = Object，W = Where，object 的主键和 where 条件都要符合
func TestGormRepo_UpdatesOW(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

		username := uuid.New().String()
		account := newAccount(username)
		require.NoError(t, repo.Create(account))
		other := newAccount(uuid.New().String())
		require.NoError(t, repo.Create(other))
		otherNickname := other.Nickname

		newNickname := uuid.New().String()
		newPassword := uuid.New().String()
		require.NoError(t, repo.UpdatesOW(account, func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		}, func(cls *models.AccountColumns) gormcnm.ColumnValueMap {
			return cls.
				Kw(cls.Nickname.Kv(newNickname)).
				Kw(cls.Password.Kv(newPassword))
		}))

		res, err := repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		})
		require.NoError(t, err)
		require.Equal(t, newNickname, res.Nickname)
		require.Equal(t, newPassword, res.Password)
		res, err = repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(other.Username))
		})
		require.NoError(t, err)
		require.Equal(t, otherNickname, res.Nickname)

		result := repo.Gorm().UpdatesOW(account, func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(other.Username))
		}, func(cls *models.AccountColumns) gormcnm.ColumnValueMap {
			return cls.Kw(cls.Nickname.Kv("updated nickname"))
		})
		require.NoError(t, result.Error)
		require.Zero(t, result.RowsAffected)

		records, err := repo.FindWithOrdering(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.ID.In([]uint{account.ID, other.ID}))
		}, func(cls *models.AccountColumns) gormcnm.Ordering { return cls.ID.Ob("asc") })
		require.NoError(t, err)
		require.Len(t, records, 2)
		require.Equal(t, []string{newNickname, otherNickname}, []string{records[0].Nickname, records[1].Nickname})
	})
}

func TestGormRepo_Invoke(t *testing.T) {
	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormRepo(gormrepo.Umc(db, &models.Account{}))

	t.Run("case-1", func(t *testing.T) {
		var passwords []string
		require.NoError(t, repo.Invoke(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Model(&models.Account{}).Where(cls.Username.In([]string{"demo-1-username", "demo-2-username"})).Distinct(cls.Password.Name()).Find(&passwords)
		}))
		t.Log(passwords)
		require.Len(t, passwords, 2)
		slices.Sort(passwords)
		require.Equal(t, []string{"demo-1-password", "demo-2-password"}, passwords)
	})

	t.Run("case-2", func(t *testing.T) {
		var nickname string
		require.NoError(t, repo.Invoke(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Model(&models.Account{}).Where(cls.Username.In([]string{"demo-1-username", "demo-2-username"})).Select("MAX(" + cls.Nickname.Name() + ")").First(&nickname)
		}))
		t.Log(nickname)
		require.Equal(t, "demo-2-nickname", nickname)
	})
}

func TestGormRepo_Create(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

		username := uuid.New().String()
		account := newAccount(username)
		require.NoError(t, repo.Create(account))
		require.NotZero(t, account.ID)

		res, err := repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		})
		require.NoError(t, err)
		require.Equal(t, username, res.Username)
	})
}

// TestGormRepo_Creates tests batch insert of multiple records
// TestGormRepo_Creates 测试批量插入多条记录
func TestGormRepo_Creates(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

		accounts := []*models.Account{
			newAccount(uuid.New().String()),
			newAccount(uuid.New().String()),
			newAccount(uuid.New().String()),
		}
		require.NoError(t, repo.Creates(&accounts))

		// Check each created record has an assigned ID
		// 验证每条记录都有已分配的 ID
		for _, account := range accounts {
			require.NotZero(t, account.ID)
		}

		// Check the database contains the three created records
		// 验证所有记录都存在于数据库中
		count, err := repo.Count(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.In([]string{
				accounts[0].Username,
				accounts[1].Username,
				accounts[2].Username,
			}))
		})
		require.NoError(t, err)
		require.Equal(t, int64(3), count)
	})
}

// TestGormRepo_CreateInBatches tests inserts with a specified batch size
// TestGormRepo_CreateInBatches 测试按指定批次大小分批插入记录
func TestGormRepo_CreateInBatches(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

		// Create 10 accounts with batch size 3
		// 创建 10 条账户记录，每批 3 条
		accounts := make([]*models.Account, 10)
		for i := range 10 {
			accounts[i] = newAccount(uuid.New().String())
		}
		require.NoError(t, repo.CreateInBatches(accounts, 3))

		// Check ID assignment across the insert batches
		// 验证每条记录都有已分配的 ID
		for _, account := range accounts {
			require.NotZero(t, account.ID)
		}

		// Check the ten accounts reached the database
		// 验证所有记录都存在于数据库中
		usernames := make([]string, len(accounts))
		for i, account := range accounts {
			usernames[i] = account.Username
		}
		count, err := repo.Count(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.In(usernames))
		})
		require.NoError(t, err)
		require.Equal(t, int64(10), count)
	})
}

func TestGormRepo_Save(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

		username := uuid.New().String()
		account := newAccount(username)
		require.NoError(t, repo.Save(account))
		require.NotZero(t, account.ID)

		newNickname := uuid.New().String()
		account.Nickname = newNickname
		require.NoError(t, repo.Save(account))

		res, err := repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		})
		require.NoError(t, err)
		require.Equal(t, newNickname, res.Nickname)
	})
}

// TestGormRepo_Clauses_Saves_Returning tests Saves with OnConflict DoNothing and Returning
// The conflicting record gets skipped, the slice becomes the records that got saved
//
// TestGormRepo_Clauses_Saves_Returning 测试 Saves 搭配 OnConflict DoNothing 与 Returning
// 冲突的记录被跳过，切片变成实际保存的那几条记录
func TestGormRepo_Clauses_Saves_Returning(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

		existing := newAccount(uuid.New().String())
		require.NoError(t, repo.Create(existing))

		username2 := uuid.New().String()
		accounts := []*models.Account{
			newAccount(existing.Username),
			newAccount(username2),
		}
		require.NoError(t, repo.Clauses(
			clause.OnConflict{
				DoNothing: true,
			},
			clause.Returning{},
		).Saves(&accounts))

		require.Len(t, accounts, 1)
		require.Equal(t, username2, accounts[0].Username)
		require.NotZero(t, accounts[0].ID)
	})
}

// TestGormRepo_Saves tests batch inserts followed with updates to the saved records
// TestGormRepo_Saves 测试批量插入或更新多条记录
func TestGormRepo_Saves(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

		// First save - should create new records
		// 首次保存 - 创建新记录
		accounts := []*models.Account{
			newAccount(uuid.New().String()),
			newAccount(uuid.New().String()),
		}
		require.NoError(t, repo.Saves(&accounts))

		for _, account := range accounts {
			require.NotZero(t, account.ID)
		}

		// Update nicknames and save again - should update existing records
		// 修改 nickname 并再次保存 - 更新现有记录
		newNickname0 := uuid.New().String()
		newNickname1 := uuid.New().String()
		accounts[0].Nickname = newNickname0
		accounts[1].Nickname = newNickname1
		require.NoError(t, repo.Saves(&accounts))

		// Check the saved nicknames
		// 验证更新
		res0, err := repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.ID.Eq(accounts[0].ID))
		})
		require.NoError(t, err)
		require.Equal(t, newNickname0, res0.Nickname)

		res1, err := repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.ID.Eq(accounts[1].ID))
		})
		require.NoError(t, err)
		require.Equal(t, newNickname1, res1.Nickname)
	})
}

func TestGormRepo_Delete(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

		username := uuid.New().String()
		account := newAccount(username)
		require.NoError(t, repo.Create(account))

		require.NoError(t, repo.Delete(account))

		exist, err := repo.Exist(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.ID.Eq(account.ID))
		})
		require.NoError(t, err)
		require.False(t, exist)
	})
}

func TestGormRepo_DeleteW(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

		username := uuid.New().String()
		account := newAccount(username)
		require.NoError(t, repo.Create(account))

		require.NoError(t, repo.DeleteW(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		}))

		exist, err := repo.Exist(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		})
		require.NoError(t, err)
		require.False(t, exist)
	})
}

// TestGormRepo_CompositePK tests a composite primary key where zero is a valid value of one field: lesson 0 of course 1
//
// TestGormRepo_CompositePK 测试联合主键，其中一个字段的零值也是有效值：课程 1 的第 0 课
func TestGormRepo_CompositePK(t *testing.T) {
	db := tests.NewMemDB(t)

	type lesson struct {
		CourseID int `gorm:"primaryKey;autoIncrement:false"`
		Position int `gorm:"primaryKey;autoIncrement:false"`
		Title    string
	}
	require.NoError(t, db.AutoMigrate(&lesson{}))
	require.NoError(t, db.Create([]*lesson{
		{
			CourseID: 1,
			Position: 0,
			Title:    "Preface",
		},
		{
			CourseID: 1,
			Position: 1,
			Title:    "Basics",
		},
		{
			CourseID: 1,
			Position: 2,
			Title:    "Practice",
		},
	}).Error)

	repo := gormrepo.NewGormRepo(db, &lesson{}, struct{}{})

	t.Run("case-1", func(t *testing.T) {
		require.NoError(t, repo.UpdatesO(&lesson{
			CourseID: 1,
			Position: 2,
		}, func(struct{}) gormcnm.ColumnValueMap {
			return gormcnm.Kw("title", "Exercises")
		}))
	})

	t.Run("case-2", func(t *testing.T) {
		// On updates GORM leaves the zero Position out of the WHERE, which reaches each lesson of course 1, so this gives an error
		// Update a row whose key holds a zero through Updates, with each key column in where
		//
		// 更新时 GORM 会把零值的 Position 从 WHERE 里去掉，课程 1 的每一课都会被改到，所以这里返回错误
		// 主键里带零值的行，用 Updates 更新，在 where 里写全主键的各列
		err := repo.UpdatesO(&lesson{
			CourseID: 1,
			Position: 0,
		}, func(struct{}) gormcnm.ColumnValueMap {
			return gormcnm.Kw("title", "Introduction")
		})
		require.ErrorIs(t, err, gorm.ErrPrimaryKeyRequired)
		require.EqualError(t, err, "Position is zero: primary key required")

		require.NoError(t, repo.Updates(func(db *gorm.DB, _ struct{}) *gorm.DB {
			return db.Where("course_id = ? AND position = ?", 1, 0)
		}, func(struct{}) map[string]any {
			return gormcnm.Kw("title", "Introduction").AsMap()
		}))
	})

	rows, err := repo.FindAll()
	require.NoError(t, err)
	require.Equal(t, []*lesson{
		{
			CourseID: 1,
			Position: 0,
			Title:    "Introduction",
		},
		{
			CourseID: 1,
			Position: 1,
			Title:    "Basics",
		},
		{
			CourseID: 1,
			Position: 2,
			Title:    "Exercises",
		},
	}, rows)

	t.Run("case-3", func(t *testing.T) {
		// On deletes GORM uses the complete key, so lesson 0 goes and the rest of course 1 stays
		// 删除时 GORM 带着整组主键去找，删掉的只有第 0 课，课程 1 的其他课还在
		require.NoError(t, repo.Delete(&lesson{
			CourseID: 1,
			Position: 0,
		}))
		rows, err := repo.FindAll()
		require.NoError(t, err)
		require.Equal(t, []*lesson{
			{
				CourseID: 1,
				Position: 1,
				Title:    "Basics",
			},
			{
				CourseID: 1,
				Position: 2,
				Title:    "Exercises",
			},
		}, rows)
	})

	t.Run("case-4", func(t *testing.T) {
		err := repo.Delete(&lesson{})
		require.ErrorIs(t, err, gorm.ErrPrimaryKeyRequired)
		require.EqualError(t, err, "CourseID, Position is zero: primary key required")
	})
}

func TestGormRepo_DeleteOW(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

		username := uuid.New().String()
		account := newAccount(username)
		require.NoError(t, repo.Create(account))
		other := newAccount(uuid.New().String())
		require.NoError(t, repo.Create(other))

		require.NoError(t, repo.DeleteOW(account, func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		}))

		accounts, err := repo.Find(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.In([]string{username, other.Username}))
		})
		require.NoError(t, err)
		require.Len(t, accounts, 1)
		require.Equal(t, other.ID, accounts[0].ID)
	})
}

func TestGormRepo_Unscoped(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

		username := uuid.New().String()
		account := newAccount(username)
		require.NoError(t, repo.Create(account))

		// soft delete
		require.NoError(t, repo.DeleteW(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		}))

		// default scope: not visible
		exist, err := repo.Exist(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		})
		require.NoError(t, err)
		require.False(t, exist)

		// unscoped: visible (soft-deleted)
		exist, err = repo.Unscoped().Exist(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		})
		require.NoError(t, err)
		require.True(t, exist)

		// unscoped hard delete
		require.NoError(t, repo.Unscoped().DeleteW(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		}))

		// unscoped: now gone
		exist, err = repo.Unscoped().Exist(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(username))
		})
		require.NoError(t, err)
		require.False(t, exist)
	})
}

// TestGormRepo_Clauses tests upserts configured through Clauses
// TestGormRepo_Clauses 测试 Clauses 方法的 upsert 操作
func TestGormRepo_Clauses(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

		// First create
		// 首次创建
		account1 := &models.Account{
			Username: uuid.New().String(),
			Password: uuid.New().String(),
			Nickname: uuid.New().String(),
		}
		require.NoError(t, repo.Create(account1))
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
		}).Create(account2))

		// Check the upsert changed the nickname
		// 验证 nickname 已被更新
		res, err := repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(account1.Username))
		})
		require.NoError(t, err)
		require.Equal(t, account2.Username, res.Username)
		require.Equal(t, account2.Nickname, res.Nickname)
		require.Equal(t, account1.Password, res.Password)
	})
}

// TestGormRepo_Clause tests type-safe upserts using Clause
// TestGormRepo_Clause 测试 Clause 方法的类型安全 upsert 操作
func TestGormRepo_Clause(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

		// First create
		// 首次创建
		account1 := &models.Account{
			Username: uuid.New().String(),
			Password: uuid.New().String(),
			Nickname: uuid.New().String(),
		}
		require.NoError(t, repo.Create(account1))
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
		}).Create(account2))

		// Check the nickname set through the typed clause
		// 验证 nickname 已被更新
		res, err := repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(account1.Username))
		})
		require.NoError(t, err)
		require.Equal(t, account2.Username, res.Username)
		require.Equal(t, account2.Nickname, res.Nickname)
		require.Equal(t, account1.Password, res.Password)
	})
}

// TestGormRepo_Clauses_Creates_Returning tests Creates with OnConflict DoNothing and Returning
// The conflicting record gets skipped, the slice becomes the records that got inserted
//
// TestGormRepo_Clauses_Creates_Returning 测试 Creates 搭配 OnConflict DoNothing 与 Returning
// 冲突的记录被跳过，切片变成实际插入的那几条记录
func TestGormRepo_Clauses_Creates_Returning(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

		existing := newAccount(uuid.New().String())
		require.NoError(t, repo.Create(existing))

		username2 := uuid.New().String()
		username3 := uuid.New().String()
		accounts := []*models.Account{
			newAccount(existing.Username),
			newAccount(username2),
			newAccount(username3),
		}
		require.NoError(t, repo.Clauses(
			clause.OnConflict{
				DoNothing: true,
			},
			clause.Returning{},
		).Creates(&accounts))

		require.Len(t, accounts, 2)
		require.Equal(t, username2, accounts[0].Username)
		require.Equal(t, username3, accounts[1].Username)
		require.NotZero(t, accounts[0].ID)
		require.NotZero(t, accounts[1].ID)
	})
}

// TestGormRepo_Clause_Creates tests batch upserts combining Clause and Creates
// TestGormRepo_Clause_Creates 测试 Clause + Creates 的批量 upsert 操作
func TestGormRepo_Clause_Creates(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&models.Account{}))

		repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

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
		require.NoError(t, repo.Creates(&accounts))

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
		}).Creates(&upsertAccounts))

		// Check the batch's updated records
		// 验证更新结果
		res1, err := repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(accounts[0].Username))
		})
		require.NoError(t, err)
		require.Equal(t, newNick1, res1.Nickname)
		require.Equal(t, accounts[0].Password, res1.Password)

		res2, err := repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(accounts[1].Username))
		})
		require.NoError(t, err)
		require.Equal(t, newNick2, res2.Nickname)

		// Check the inserted account
		// 验证新插入的记录
		res4, err := repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(upsertAccounts[2].Username))
		})
		require.NoError(t, err)
		require.Equal(t, newNick4, res4.Nickname)

		// Check the untouched account retains its nickname
		// 验证原始账户未受影响
		res3, err := repo.First(func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
			return db.Where(cls.Username.Eq(accounts[2].Username))
		})
		require.NoError(t, err)
		require.Equal(t, preNick3, res3.Nickname)
	})
}

// TestGormRepo_DerivedRepoReuse tests a repo from Modeled / Unscoped / Clauses can be saved and reused,
// each use starts clean and does not take the conditions of the previous use
//
// TestGormRepo_DerivedRepoReuse 测试 Modeled / Unscoped / Clauses 得到的 repo 可以存下来多次调用，
// 每次调用都是干净的，不会带上前一次调用的条件
func TestGormRepo_DerivedRepoReuse(t *testing.T) {
	db := tests.NewMemDB(t)
	createDemoAccounts(t, db)

	repo := gormrepo.NewGormRepo(gormrepo.Use(db, &models.Account{}))

	demo1 := func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq("demo-1-username"))
	}
	demo2 := func(db *gorm.DB, cls *models.AccountColumns) *gorm.DB {
		return db.Where(cls.Username.Eq("demo-2-username"))
	}

	t.Run("case-1", func(t *testing.T) {
		modeled := repo.Modeled()
		require.Equal(t, "demo-1-username", rese.P1(modeled.First(demo1)).Username)
		require.Equal(t, "demo-2-username", rese.P1(modeled.First(demo2)).Username)
	})

	t.Run("case-2", func(t *testing.T) {
		unscoped := repo.Unscoped()
		require.Equal(t, "demo-1-username", rese.P1(unscoped.First(demo1)).Username)
		require.Equal(t, "demo-2-username", rese.P1(unscoped.First(demo2)).Username)
	})

	t.Run("case-3", func(t *testing.T) {
		locking := repo.Clauses(clause.Locking{
			Strength: clause.LockingStrengthUpdate,
		})
		require.Equal(t, "demo-1-username", rese.P1(locking.First(demo1)).Username)
		require.Equal(t, "demo-2-username", rese.P1(locking.First(demo2)).Username)
	})
}
