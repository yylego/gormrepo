// Package example11_test shows the columns of embedded structs, both kinds of embedding read the same as the struct fields:
//   - gorm.Model is embedded with no field name: cls.ID works at once, and cls.ModelColumns is the whole group
//   - Contact is embedded with field names: cls.Contact.Phone and cls.Backup.Phone are columns of two separate groups
//
// Student and Coach embed the same structs, hence share the column types ModelColumns and ContactColumns
// A condition and an ordering written once on a shared type work with each table that embeds it
// The groups come from WithNestedColumns(true) and WithNestedTypeNames in internal/models/models.gen_test.go
//
// example11_test 演示嵌入结构体的列，两种嵌入的写法都跟模型字段一致：
//   - gorm.Model 是匿名嵌套：cls.ID 直接可用，cls.ModelColumns 是整组列
//   - Contact 是具名嵌套：cls.Contact.Phone 和 cls.Backup.Phone 靠字段名区分两组列
//
// Student 和 Coach 嵌入同样的结构体，所以共用 ModelColumns 和 ContactColumns 这两个列类型
// 针对共用类型写一次条件和排序，嵌入它的每张表都能用
// 分组由 internal/models/models.gen_test.go 里的 WithNestedColumns(true) 和 WithNestedTypeNames 生成
package example11_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/yylego/done"
	"github.com/yylego/gormcnm"
	"github.com/yylego/gormrepo"
	"github.com/yylego/gormrepo/gormclass"
	"github.com/yylego/gormrepo/internal/examples/example11/internal/models"
	"github.com/yylego/rese"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	studentRepo = gormrepo.NewRepo(gormclass.Use(&models.Student{}))
	coachRepo   = gormrepo.NewRepo(gormclass.Use(&models.Coach{}))
)

// newCaseDB opens a new database with two students and two coaches in each test
// newCaseDB 给每个测试开一个新库，里面有两个学生和两个教练
func newCaseDB(t *testing.T) *gorm.DB {
	dsn := fmt.Sprintf("file:db-%s?mode=memory&cache=shared", uuid.New().String())
	db := rese.P1(gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}))
	t.Cleanup(func() { rese.F0(rese.P1(db.DB()).Close) })

	done.Done(db.AutoMigrate(&models.Student{}, &models.Coach{}))
	done.Done(db.Create([]*models.Student{
		{
			Name: "Alice",
			Contact: models.Contact{
				Phone:   "100-0001",
				Address: "Room 101",
			},
			Backup: models.Contact{
				Phone:   "100-0002",
				Address: "Room 102",
			},
		},
		{
			Name: "Bob",
			Contact: models.Contact{
				Phone:   "100-0002",
				Address: "Room 102",
			},
		},
	}).Error)
	done.Done(db.Create([]*models.Coach{
		{
			Name:    "Chloe",
			Subject: "math",
			Contact: models.Contact{
				Phone:   "200-0001",
				Address: "Room 201",
			},
		},
		{
			Name:    "David",
			Subject: "music",
			Contact: models.Contact{
				Phone:   "200-0002",
				Address: "Room 202",
			},
		},
	}).Error)
	return db
}

// matchContact is a condition on the shared ContactColumns, the group passed in decides the table and the prefix
// matchContact 是针对共用类型 ContactColumns 的条件，传哪一组列，就查哪张表、哪个前缀
func matchContact(db *gorm.DB, contact models.ContactColumns, phone string) *gorm.DB {
	return db.Where(contact.Phone.Eq(phone))
}

// newestFirst is an ordering on the shared ModelColumns, it works with each struct that embeds gorm.Model
// newestFirst 是针对共用类型 ModelColumns 的排序，带有 gorm.Model 的模型都能用
func newestFirst(cls models.ModelColumns) gormcnm.Ordering {
	return cls.CreatedAt.Ob("desc").Ob(cls.ID.Ob("desc"))
}

func TestAnonymousEmbedding(t *testing.T) {
	repo := studentRepo.With(t.Context(), newCaseDB(t))

	// cls.ID and cls.DeletedAt come from gorm.Model, with no group name in front
	// cls.ID 和 cls.DeletedAt 来自 gorm.Model，前面不用写组名
	student, err := repo.First(func(db *gorm.DB, cls *models.StudentColumns) *gorm.DB {
		return db.Where(cls.ID.Eq(2)).Where(cls.DeletedAt.IsNull())
	})
	require.NoError(t, err)
	require.Equal(t, "Bob", student.Name)
}

func TestNamedEmbedding(t *testing.T) {
	repo := studentRepo.With(t.Context(), newCaseDB(t))

	// The columns are contact_phone and backup_phone, distinguished through the field names in front
	// 对应的列是 contact_phone 和 backup_phone，靠前面的字段名区分
	student, err := repo.First(func(db *gorm.DB, cls *models.StudentColumns) *gorm.DB {
		return db.Where(cls.Contact.Phone.Eq("100-0001")).Where(cls.Backup.Phone.Eq("100-0002"))
	})
	require.NoError(t, err)
	require.Equal(t, "Alice", student.Name)
}

func TestUpdateNamedEmbedding(t *testing.T) {
	repo := studentRepo.With(t.Context(), newCaseDB(t))

	// Just the backup contact changes
	// 只改备用联系方式
	require.NoError(t, repo.UpdatesM(func(db *gorm.DB, cls *models.StudentColumns) *gorm.DB {
		return db.Where(cls.Name.Eq("Bob"))
	}, func(cls *models.StudentColumns) gormcnm.ColumnValueMap {
		return cls.Kw(cls.Backup.Phone.Kv("100-0003")).Kw(cls.Backup.Address.Kv("Room 103"))
	}))

	student, err := repo.First(func(db *gorm.DB, cls *models.StudentColumns) *gorm.DB {
		return db.Where(cls.Name.Eq("Bob"))
	})
	require.NoError(t, err)
	require.Equal(t, models.Contact{
		Phone:   "100-0002",
		Address: "Room 102",
	}, student.Contact)
	require.Equal(t, models.Contact{
		Phone:   "100-0003",
		Address: "Room 103",
	}, student.Backup)
}

func TestSharedCondition(t *testing.T) {
	db := newCaseDB(t)

	t.Run("case-1", func(t *testing.T) {
		student, err := studentRepo.With(t.Context(), db).First(func(db *gorm.DB, cls *models.StudentColumns) *gorm.DB {
			return matchContact(db, cls.Contact, "100-0002")
		})
		require.NoError(t, err)
		require.Equal(t, "Bob", student.Name)
	})

	t.Run("case-2", func(t *testing.T) {
		// The same phone, now matched against the backup contact
		// 同一个电话，这次查的是备用联系方式
		student, err := studentRepo.With(t.Context(), db).First(func(db *gorm.DB, cls *models.StudentColumns) *gorm.DB {
			return matchContact(db, cls.Backup, "100-0002")
		})
		require.NoError(t, err)
		require.Equal(t, "Alice", student.Name)
	})

	t.Run("case-3", func(t *testing.T) {
		// The same condition on a different table
		// 同一个条件用在另一张表上
		coach, err := coachRepo.With(t.Context(), db).First(func(db *gorm.DB, cls *models.CoachColumns) *gorm.DB {
			return matchContact(db, cls.Contact, "200-0002")
		})
		require.NoError(t, err)
		require.Equal(t, "David", coach.Name)
	})
}

func TestSharedOrdering(t *testing.T) {
	db := newCaseDB(t)

	students, err := studentRepo.With(t.Context(), db).FindN(func(db *gorm.DB, cls *models.StudentColumns) *gorm.DB {
		return db
	}, func(cls *models.StudentColumns) gormcnm.Ordering {
		return newestFirst(cls.ModelColumns)
	}, 1)
	require.NoError(t, err)
	require.Len(t, students, 1)
	require.Equal(t, "Bob", students[0].Name)

	coaches, err := coachRepo.With(t.Context(), db).FindN(func(db *gorm.DB, cls *models.CoachColumns) *gorm.DB {
		return db
	}, func(cls *models.CoachColumns) gormcnm.Ordering {
		return newestFirst(cls.ModelColumns)
	}, 1)
	require.NoError(t, err)
	require.Len(t, coaches, 1)
	require.Equal(t, "David", coaches[0].Name)
}
