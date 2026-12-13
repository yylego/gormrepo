package gormrepo

import (
	"strings"

	"github.com/pkg/errors"
	"github.com/yylego/gormcnm"
	"github.com/yylego/gormrepo/gormclass"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// GormRepo is the main repo built on GormWrap, each method returns (T, error) in place of *gorm.DB
// Beyond the GORM methods it adds the extras GORM does not give, e.g. FindO / FindC / Exist / ScanOne / ScanList
// New conveniences go here, and GormWrap stays as the plain GORM counterpart
//
// GormRepo 是基于 GormWrap 构建的主仓储，每个方法返回 (结果, error)，不返回 *gorm.DB
// 在 GORM 官方方法之外，加上 GORM 没有的便利，如 FindO / FindC / Exist / ScanOne / ScanList
// 新的便利都加在这里，GormWrap 只保持跟 GORM 官方一一对应
type GormRepo[MOD any, CLS any] struct {
	db  *gorm.DB // Database connection // 数据库连接
	cls CLS      // Column definitions // 列定义
}

// NewGormRepo creates a new GormRepo instance with database connection and column definitions
// The MOD param is used to deduce the type, its value is not used
// Conditions on db remain in effect, and Session keeps those added in one operation from leaking into the next
//
// NewGormRepo 使用数据库连接和列定义创建新的 GormRepo 实例
// MOD 参数用于类型推断，其值不使用
// db 上已有的条件一直有效；Session 让每次操作追加的条件只在当次生效，不会带到下一次
func NewGormRepo[MOD any, CLS any](db *gorm.DB, _ *MOD, cls CLS) *GormRepo[MOD, CLS] {
	return &GormRepo[MOD, CLS]{
		db:  db.Session(&gorm.Session{}),
		cls: cls,
	}
}

// First finds the first record matching the where condition
// Returns the found record; missing records and failed queries produce an error
//
// First 查找符合 where 条件的第一条记录
// 返回找到的记录，如果未找到或查询失败则返回错误
func (repo *GormRepo[MOD, CLS]) First(where func(db *gorm.DB, cls CLS) *gorm.DB) (*MOD, error) {
	var result = new(MOD)
	if err := repo.Gorm().First(where, result).Error; err != nil {
		return nil, err
	}
	return result, nil
}

// FirstE finds the first record with structured error handling
// Returns ErrorOrNotExist to distinguish missing records from the remaining errors
//
// FirstE 查找第一条记录，带有结构化错误处理
// 返回 ErrorOrNotExist 以区分记录未找到和其他错误
func (repo *GormRepo[MOD, CLS]) FirstE(where func(db *gorm.DB, cls CLS) *gorm.DB) (*MOD, *ErrorOrNotExist) {
	var result = new(MOD)
	if err := repo.Gorm().First(where, result).Error; err != nil {
		return nil, NewErrorOrNotExist(err)
	}
	return result, nil
}

// Where applies the where condition and returns the gorm.DB to enable chaining
// Use this to perform custom operations outside GormRepo's methods
//
// Where 应用 where 条件并返回 gorm.DB 以便链式调用
// 当需要 GormRepo 未提供的自定义操作时使用
func (repo *GormRepo[MOD, CLS]) Where(where func(db *gorm.DB, cls CLS) *gorm.DB) *gorm.DB {
	return where(repo.db, repo.cls)
}

// Exist checks if any record matches the where condition
// Returns true if at least one record exists, false otherwise
// The where chain goes as it is into SELECT EXISTS (...), so its GROUP BY, HAVING and LIMIT take effect as written
//
// Exist 检查是否存在符合 where 条件的记录
// 如果至少存在一条记录则返回 true，否则返回 false
// 查询原样放进 SELECT EXISTS (...)，其中的 GROUP BY、HAVING、LIMIT 都按写的生效
func (repo *GormRepo[MOD, CLS]) Exist(where func(db *gorm.DB, cls CLS) *gorm.DB) (bool, error) {
	var exists bool
	nested := where(repo.db.Model(new(MOD)), repo.cls)
	// GORM leaves a nested SELECT holding an error blank, and the database then reports a syntax error in place of the cause
	// An error raised inside db.Scopes(...) is not here yet, since GORM runs the scopes when the SELECT is sent
	//
	// 子查询带着错误时 GORM 会留空，数据库报的就成了语法错误，看不到原先的错误
	// db.Scopes(...) 里产生的错误这时还没有出现，因为 GORM 到查询时才执行 scope
	if err := nested.Error; err != nil {
		return false, err
	}
	if err := newOutside(nested).Raw("SELECT EXISTS (?)", nested).Scan(&exists).Error; err != nil {
		return false, err
	}
	return exists, nil
}

// newOutside gives a blank *gorm.DB, with no conditions on it, to send the SELECT that goes around nested
// It keeps the settings of nested, and the clauses of plugins (named with "gorm:" in front):
// with dbresolver, Clauses(dbresolver.Write) must send the outside SELECT to the same database as the rest
//
// newOutside 给包在 nested 外面的那层 SELECT 准备一个不带条件的 *gorm.DB
// 它保留 nested 上的设置，以及插件的子句（名字以 "gorm:" 开头）：
// 例如用 Clauses(dbresolver.Write) 指定主库时，外层的 SELECT 也要查主库
func newOutside(nested *gorm.DB) *gorm.DB {
	outside := nested.Session(&gorm.Session{
		NewDB: true,
	}).Clauses() // Clauses() with no param gives a new statement to write on // 不带参数的 Clauses() 得到一个可写的新 Statement
	nested.Statement.Settings.Range(func(name, value any) bool {
		outside.Statement.Settings.Store(name, value)
		return true
	})
	for name, value := range nested.Statement.Clauses {
		if strings.HasPrefix(name, "gorm:") {
			outside.Statement.Clauses[name] = value
		}
	}
	return outside
}

// Find retrieves records matching the where condition
// Returns a slice of records; failed queries produce an error
//
// Find 检索所有符合 where 条件的记录
// 返回记录切片，如果查询失败则返回错误
func (repo *GormRepo[MOD, CLS]) Find(where func(db *gorm.DB, cls CLS) *gorm.DB) ([]*MOD, error) {
	var results []*MOD
	if err := repo.Gorm().Find(where, &results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

// FindAll retrieves each record of the MOD table, with no condition
// Saves passing a where function that returns db unchanged
//
// FindAll 检索 MOD 表的全部记录，不带条件
// 省去传一个原样返回 db 的 where 函数
func (repo *GormRepo[MOD, CLS]) FindAll() ([]*MOD, error) {
	return repo.Find(func(db *gorm.DB, cls CLS) *gorm.DB {
		return db
	})
}

// FindO retrieves records matching the where condition with ordering
// O = Ordering, returns matching records in the specified sequence
//
// FindO 检索符合 where 条件的记录并按指定顺序排序
// O = Ordering，返回所有匹配记录并按指定顺序排列
func (repo *GormRepo[MOD, CLS]) FindO(where func(db *gorm.DB, cls CLS) *gorm.DB, ordering func(cls CLS) gormcnm.Ordering) ([]*MOD, error) {
	var results []*MOD
	db := where(repo.db, repo.cls)
	db = db.Order(ordering(repo.cls).Ox())
	if err := db.Find(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

// FindN retrieves the first size records matching the where condition, in the given ordering
// The ordering is a required param: without ORDER BY the first N records come in no fixed sequence
// Size zero gives an empty slice. Size -1 removes the limit. Values below -1 give an error.
//
// Set the count with the size param, and write no Limit in where or its scopes. With Limit(N) in where and size 0, the result has up to N records and not 0,
// since GORM itself takes the second Limit(0) as unset and keeps the first Limit(N)
// At present we choose to keep this the same as GORM: it comes up just when two conflicting counts are set at once
//
// FindN 按指定排序检索符合 where 条件的前 size 条记录
// 排序是必填参数：不排序的话，"前 N 条"是哪几条数据库不保证
// 条数为零时返回空切片，为 -1 时不限条数，小于 -1 时返回错误。
//
// 要几条只用最后的 size 参数指定，where 和它用到的 scope 里都不要写 Limit。如果 where 里写 Limit(N)，size 又传 0，返回的是最多 N 条而不是 0 条，
// 因为 GORM 原本就把后面的 Limit(0) 当成没有设置，沿用前面的 Limit(N)
// 目前决定保持 GORM 的行为：只有同一次调用里写两个矛盾的条数才会遇到
func (repo *GormRepo[MOD, CLS]) FindN(where func(db *gorm.DB, cls CLS) *gorm.DB, ordering func(cls CLS) gormcnm.Ordering, size int) ([]*MOD, error) {
	if size < -1 {
		return nil, errors.Errorf("size %d is below -1", size)
	}
	var results []*MOD
	if err := where(repo.db, repo.cls).Order(ordering(repo.cls).Ox()).Limit(size).Find(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

// FindPage retrieves paginated records with ordering
// Uses Pagination struct to give the offset and the limit
// The ordering is a required param: paging without ORDER BY can give repeats and gaps across pages
//
// FindPage 使用排序检索分页记录
// 使用 Pagination 结构体指定偏移和限制
// 排序是必填参数：不排序就分页，翻页时数据可能重复或漏掉
func (repo *GormRepo[MOD, CLS]) FindPage(where func(db *gorm.DB, cls CLS) *gorm.DB, ordering func(cls CLS) gormcnm.Ordering, page *Pagination) ([]*MOD, error) {
	if err := page.validate(); err != nil {
		return nil, err
	}
	var results []*MOD
	if err := where(repo.db, repo.cls).Order(ordering(repo.cls).Ox()).Limit(page.Limit).Offset(page.Offset).Find(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

// FindPageAndCount retrieves paginated records with ordering and returns total count
// Same as FindC with the Pagination as the paging callback, the ordering is required as in FindPage
// Set Limit/Offset with page and not in where, where they also cut the count
//
// FindPageAndCount 使用排序检索分页记录并返回总数
// 等同于 FindC，分页回调用 Pagination；排序跟 FindPage 一样是必填参数
// Limit/Offset 只用 page 指定，不要写在 where 里，否则总数也会跟着变少
func (repo *GormRepo[MOD, CLS]) FindPageAndCount(where func(db *gorm.DB, cls CLS) *gorm.DB, ordering func(cls CLS) gormcnm.Ordering, page *Pagination) ([]*MOD, int64, error) {
	if err := page.validate(); err != nil {
		return nil, 0, err
	}
	return repo.FindC(where, ordering, func(db *gorm.DB, cls CLS) *gorm.DB {
		return db.Limit(page.Limit).Offset(page.Offset)
	})
}

// FindC retrieves the page records and the count of matching records across pages
// The ordering is a required param, and the paging callback gets the *gorm.DB with the where and the ordering on it, then adds Limit/Offset
// Use FindPageAndCount on plain paging; FindC fits paging that needs code, e.g. paging just when a page index is given
// The count is how many rows the where chain gives without paging: it runs as SELECT count(*) FROM (where chain),
// built apart from the page, so it matches the rows even with GROUP BY, DISTINCT and chosen SELECT columns
//
// Conditions belong in the where callback, the count does not see those added in the paging callback
// Limit/Offset belong in the paging callback. With Limit(10) in the where callback, 50 matching records give a count of 10
// At present we choose to count this way: paging has its own callback, and GROUP BY and DISTINCT come out right
// When where selects two columns with one name, e.g. "accounts.*, orders.id", MySQL rejects the count: give one of them an alias
//
// FindC 检索当前页记录，并返回去掉分页后符合条件的总数
// 排序是必填参数，分页回调拿到的是已经带上 where 和排序的 *gorm.DB，在上面加 Limit/Offset
// 普通分页用 FindPageAndCount；分页部分要写逻辑时用 FindC，例如只有传了页码才分页
// 总数就是 where 不分页时查出的行数：另拼一条不带分页的查询，按 SELECT count(*) FROM (where 查询) 来数，
// 所以 GROUP BY、DISTINCT、只选部分列时，总数都跟查出来的行一致
//
// 筛选条件只写在 where 回调里，写进分页回调的条件不计入总数
// Limit/Offset 只写在分页回调里。如果把 Limit(10) 写进 where 回调，符合条件的有 50 条，总数也只会是 10
// 目前决定按这个方式计数：分页有专门的回调，而且 GROUP BY 和 DISTINCT 的总数也是对的
// where 选出两个同名的列时（例如 "accounts.*, orders.id"），MySQL 会拒绝计数，给其中一个起别名即可
func (repo *GormRepo[MOD, CLS]) FindC(where func(db *gorm.DB, cls CLS) *gorm.DB, ordering func(cls CLS) gormcnm.Ordering, paging func(db *gorm.DB, cls CLS) *gorm.DB) ([]*MOD, int64, error) {
	var results []*MOD
	if err := paging(where(repo.db.Model(new(MOD)), repo.cls).Order(ordering(repo.cls).Ox()), repo.cls).Find(&results).Error; err != nil {
		return nil, 0, err
	}
	var count int64
	unpaged := where(repo.db.Model(new(MOD)), repo.cls)
	if err := newOutside(unpaged).Table("(?) AS unpaged", unpaged).Count(&count).Error; err != nil {
		return nil, 0, err
	}
	return results, count, nil
}

// Count returns the number of records matching the where condition
//
// Count 返回符合 where 条件的记录数量
func (repo *GormRepo[MOD, CLS]) Count(where func(db *gorm.DB, cls CLS) *gorm.DB) (int64, error) {
	var count int64
	if err := where(repo.db, repo.cls).Model(new(MOD)).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// Pluck returns the values of one column across records matching the where condition
// The result type T comes from the column, e.g. cls.Username (ColumnName[string]) gives []string
//
// Pluck 返回符合 where 条件的记录中某一列的值
// 结果类型 T 由列决定，例如 cls.Username（ColumnName[string]）得到 []string
func (repo *GormRepo[MOD, CLS]) Pluck[T any](where func(db *gorm.DB, cls CLS) *gorm.DB, column func(cls CLS) gormcnm.ColumnName[T]) ([]T, error) {
	var values []T
	if err := where(repo.db, repo.cls).Model(new(MOD)).Pluck(column(repo.cls).Name(), &values).Error; err != nil {
		return nil, err
	}
	return values, nil
}

// Scan selects from the MOD table and scans rows into a result struct T
// Fits Select / Joins / Group queries whose rows do not match MOD, e.g. repo.Scan[AccountInfo](where)
//
// Scan 在 MOD 对应的表上查询，并把结果行扫描到结构体 T
// 适合 Select / Joins / Group 等结果行与 MOD 不一致的查询，例如 repo.Scan[AccountInfo](where)
func (repo *GormRepo[MOD, CLS]) Scan[T any](where func(db *gorm.DB, cls CLS) *gorm.DB) ([]T, error) {
	var results []T
	// Model 用 new(MOD) 的缘由见 GormRepo 的 Modeled 函数体：Scan 内部调用的 Rows() 没有 Dest，GORM 把 Model 当 Dest 用
	if err := where(repo.db.Model(new(MOD)), repo.cls).Scan(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

// ScanList scans result rows and also passes the RES columns to the callback.
// RES needs column definitions; use AsName with result columns to get type-checked aliases.
//
// ScanList 扫描结果列表，并把 RES 的列定义传给回调。
// RES 需要列定义；通过 AsName 引用结果列时，别名具有类型检查。
func (repo *GormRepo[MOD, CLS]) ScanList[RES any, PRES interface {
	*RES
	gormclass.ColumnsInterface[CLSR]
}, CLSR any](where func(db *gorm.DB, cls CLS, res CLSR) *gorm.DB) ([]RES, error) {
	return repo.Scan[RES](func(db *gorm.DB, cls CLS) *gorm.DB {
		return where(db, cls, PRES(new(RES)).Columns())
	})
}

// ScanItem scans just one result row and passes the RES columns to the callback.
// As in ScanList, RES needs column definitions. Zero rows and two rows and up both return an error.
//
// ScanItem 扫描恰好一条结果，并把 RES 的列定义传给回调。
// 与 ScanList 一样，RES 需要列定义。零行或多行均返回错误。
func (repo *GormRepo[MOD, CLS]) ScanItem[RES any, PRES interface {
	*RES
	gormclass.ColumnsInterface[CLSR]
}, CLSR any](where func(db *gorm.DB, cls CLS, res CLSR) *gorm.DB) (RES, error) {
	return repo.ScanOne[RES](func(db *gorm.DB, cls CLS) *gorm.DB {
		return where(db, cls, PRES(new(RES)).Columns())
	})
}

// ScanOne selects one value, such as an aggregate, from the MOD table and returns it
// Fails when the select gives no row, and fails on two rows and up, so a missing value does not come back as a silent zero
// Example: repo.ScanOne[int](func(db, cls) *gorm.DB { return db.Select(cls.Age.COALESCE().Max()) })
//
// ScanOne 在 MOD 对应的表上查询一个值（如聚合结果）并返回
// 查不到行、或查出多行时都报错，查不到的值不会悄悄变成零值
// 示例：repo.ScanOne[int](func(db, cls) *gorm.DB { return db.Select(cls.Age.COALESCE().Max()) })
func (repo *GormRepo[MOD, CLS]) ScanOne[T any](where func(db *gorm.DB, cls CLS) *gorm.DB) (T, error) {
	var zero T
	results, err := repo.Scan[T](where)
	if err != nil {
		return zero, err
	}
	if len(results) != 1 {
		return zero, errors.Errorf("scan one: got %d rows, want 1", len(results))
	}
	return results[0], nil
}

// Update changes one column in records matching the where condition
// Uses newValue to give the column name and the value
//
// Update 更新符合 where 条件的记录的单个列
// 使用 newValue 指定列名和值
func (repo *GormRepo[MOD, CLS]) Update(where func(db *gorm.DB, cls CLS) *gorm.DB, newValue func(cls CLS) (string, any)) error {
	if err := repo.Gorm().Update(where, newValue).Error; err != nil {
		return err
	}
	return nil
}

// Updates changes multiple columns in records matching the where condition
// Uses newValues to give the column-value pairs
//
// Updates 更新符合 where 条件的记录的多个列
// 使用 newValues 指定列值对
func (repo *GormRepo[MOD, CLS]) Updates(where func(db *gorm.DB, cls CLS) *gorm.DB, newValues func(cls CLS) map[string]any) error {
	if err := repo.Gorm().Updates(where, newValues).Error; err != nil {
		return err
	}
	return nil
}

// UpdatesM updates multiple columns using ColumnValueMap without an explicit AsMap() invocation
// Usage: repo.UpdatesM(where, func(cls CLS) gormcnm.ColumnValueMap { return cls.Kw(cls.Name.Kv("x"))... })
//
// UpdatesM 使用 ColumnValueMap 更新多列，提供流畅的 API，无需调用 AsMap()
// 用法：repo.UpdatesM(where, func(cls CLS) gormcnm.ColumnValueMap { return cls.Kw(cls.Name.Kv("x"))... })
func (repo *GormRepo[MOD, CLS]) UpdatesM(where func(db *gorm.DB, cls CLS) *gorm.DB, newValues func(cls CLS) gormcnm.ColumnValueMap) error {
	return repo.Updates(where, func(cls CLS) map[string]any {
		return newValues(cls).AsMap()
	})
}

// UpdatesO locates object using its primary key and takes updated values from ColumnValueMap
// O = Object, GORM locates the record with the object's primary key
// A zero primary key gets an error, check it with errors.Is(err, gorm.ErrPrimaryKeyRequired)
//
// UpdatesO 使用主键作为条件更新对象，使用 ColumnValueMap 指定更新值
// O = Object，GORM 用 object 的主键定位要更新的记录
// 主键为零值时返回错误，用 errors.Is(err, gorm.ErrPrimaryKeyRequired) 判断
func (repo *GormRepo[MOD, CLS]) UpdatesO(object *MOD, newValues func(cls CLS) gormcnm.ColumnValueMap) error {
	return repo.Gorm().UpdatesO(object, newValues).Error
}

// UpdatesC updates object using combined conditions: primary key from object plus where clause
// C = Combined, combines the object's primary key with where conditions to locate records
// A zero primary key gets an error, the same as in UpdatesO
// Take care with OR conditions, the same as in GORM: db.Where(a).Or(b) becomes a OR b AND id = 1 and changes more rows
// Group them in where: db.Scopes(cls.Name.Qx("=?", "a").OR(cls.Name.Qx("=?", "b")).Scope())
// The reason this stays the same as GORM is written at UpdatesC of GormWrap
//
// UpdatesC 使用组合条件更新对象：object 的主键加上 where 子句
// C = Combined，同时使用 object 主键和 where 条件进行精确定位
// 主键为零值时返回错误，跟 UpdatesO 一样
// 使用“或者”条件时要留意，跟 GORM 一样：db.Where(a).Or(b) 会变成 a OR b AND id = 1，改到更多行
// 需要在 where 里自己括成一组：db.Scopes(cls.Name.Qx("=?", "a").OR(cls.Name.Qx("=?", "b")).Scope())
// 保持跟 GORM 一样的缘由，写在 GormWrap 的 UpdatesC 上
func (repo *GormRepo[MOD, CLS]) UpdatesC(object *MOD, where func(db *gorm.DB, cls CLS) *gorm.DB, newValues func(cls CLS) gormcnm.ColumnValueMap) error {
	return repo.Gorm().UpdatesC(object, where, newValues).Error
}

// Invoke executes a custom operation using the database connection and column definitions
// Returns the custom operation's resulting error
//
// Invoke 使用数据库连接和列定义执行自定义操作
// 返回自定义操作产生的错误
func (repo *GormRepo[MOD, CLS]) Invoke(run func(db *gorm.DB, cls CLS) *gorm.DB) error {
	if err := run(repo.db, repo.cls).Error; err != nil {
		return err
	}
	return nil
}

// Create inserts a new record into the database
// Creation populates the record's primary key
//
// Create 向数据库插入一条新记录
// 创建后记录的主键将被填充
func (repo *GormRepo[MOD, CLS]) Create(one *MOD) error {
	if err := repo.db.Create(one).Error; err != nil {
		return err
	}
	return nil
}

// Creates inserts multiple records into the database in batch
// Creation populates the records' primary keys
// Takes the address of the slice, as db.Create(&users) does in GORM: with clause.Returning GORM rewrites the slice
// into the records the database returned, e.g. with OnConflict DoNothing the slice shrinks to the inserted records
//
// Creates 批量向数据库插入多条记录
// 创建后所有记录的主键将被填充
// 参数是切片的地址，跟 GORM 的 db.Create(&users) 一致：搭配 clause.Returning 时 GORM 会把切片改写成数据库返回的记录，
// 例如再配上 OnConflict DoNothing，切片就缩成实际插入的那几条
func (repo *GormRepo[MOD, CLS]) Creates(ones *[]*MOD) error {
	if err := repo.db.Create(ones).Error; err != nil {
		return err
	}
	return nil
}

// CreateInBatches divides inserts into batches to reduce database load and RAM use
// batchSize sets the maximum row count in each batch
// Takes the slice itself, as GORM does, and its length does not change
// With OnConflict DoNothing plus clause.Returning, GORM writes the inserted records from the front of each batch and leaves the rest as it was,
// so the slice can end up with the same record twice: do not read it, and use Creates when the inserted records are wanted
//
// CreateInBatches 分批插入记录以减少数据库和内存压力
// batchSize 用来限制每批的记录数
// 参数是切片本身，跟 GORM 一致，切片长度不变
// OnConflict DoNothing 搭配 clause.Returning 时，GORM 把实际插入的记录从每批的开头依次写回，后面的位置保持原样，
// 同一条记录可能出现两次：这时不要再读这个切片，要拿到实际插入的记录请用 Creates
func (repo *GormRepo[MOD, CLS]) CreateInBatches(ones []*MOD, batchSize int) error {
	return repo.Gorm().CreateInBatches(ones, batchSize).Error
}

// Save inserts a record with a zero primary key; otherwise it attempts an update
// With no explicit Select, an update affecting zero rows falls back to an insert unless it fails
// A PK conflict on that insert can update a record outside the WHERE conditions. Use UpdatesC to enforce those conditions.
//
// Save 在主键为零值时创建记录，否则尝试更新记录
// 未显式指定 Select 时，更新未报错且影响零行会回退为创建记录
// 回退时遇到主键冲突，可能更新 WHERE 范围外的记录。需要限制更新范围时用 UpdatesC。
func (repo *GormRepo[MOD, CLS]) Save(one *MOD) error {
	if err := repo.db.Save(one).Error; err != nil {
		return err
	}
	return nil
}

// Saves sends the slice through GORM's batch creation path
// Adds OnConflict{UpdateAll: true} when no ON CONFLICT clause is set
// Takes the address of the slice, same as Creates
//
// Saves 通过 GORM 的批量创建流程保存切片中的记录
// 未设置 ON CONFLICT 子句时，自动添加 OnConflict{UpdateAll: true}
// 参数是切片的地址，跟 Creates 一致
func (repo *GormRepo[MOD, CLS]) Saves(ones *[]*MOD) error {
	if err := repo.db.Save(ones).Error; err != nil {
		return err
	}
	return nil
}

// Delete deletes the given record using its primary key
// A primary key with each field at zero gets an error, check it with errors.Is(err, gorm.ErrPrimaryKeyRequired)
//
// Delete 使用主键删除给定记录
// 主键全为零值时返回错误，用 errors.Is(err, gorm.ErrPrimaryKeyRequired) 判断
func (repo *GormRepo[MOD, CLS]) Delete(one *MOD) error {
	return repo.Gorm().Delete(one).Error
}

// DeleteW deletes records matching the where condition
// W = Where, uses where condition instead of object primary key
//
// DeleteW 删除符合 where 条件的记录
// W = Where，使用 where 条件而不是对象主键
func (repo *GormRepo[MOD, CLS]) DeleteW(where func(db *gorm.DB, cls CLS) *gorm.DB) error {
	// GORM Delete needs valid instance, not nil, otherwise gets ErrInvalidValue
	// GORM Delete 需要有效实例，不能为 nil，否则报 ErrInvalidValue 错误
	if err := where(repo.db, repo.cls).Delete(new(MOD)).Error; err != nil {
		return err
	}
	return nil
}

// DeleteM deletes the given object subject to an extra where condition
// M = Model + Where, combines object with where condition
// Group OR conditions in where, see UpdatesC
// The primary key gets the same check as in Delete
//
// DeleteM 删除给定对象并附加 where 条件
// M = Model + Where，组合对象和 where 条件
// 主键的检查跟 Delete 一样
// “或者”条件需要在 where 里自己括成一组，写法见 UpdatesC
func (repo *GormRepo[MOD, CLS]) DeleteM(one *MOD, where func(db *gorm.DB, cls CLS) *gorm.DB) error {
	return repo.Gorm().DeleteM(one, where).Error
}

// Unscoped disables soft-delete scope and returns a new GormRepo
// Enables permanent deletion via method chaining: repo.Unscoped().DeleteW(...)
//
// Unscoped 禁用软删除作用域并返回新的 GormRepo
// 通过方法链实现永久删除：repo.Unscoped().DeleteW(...)
func (repo *GormRepo[MOD, CLS]) Unscoped() *GormRepo[MOD, CLS] {
	return NewGormRepo[MOD, CLS](repo.db.Unscoped(), (*MOD)(nil), repo.cls)
}

// Clauses adds clauses to the database and returns a new GormRepo
// Supports upserts and clause-based operations via method chaining
// Example: repo.Clauses(clause.OnConflict{...}).Create(&record)
//
// Clauses 向数据库添加子句并返回新的 GormRepo
// 通过方法链支持 upsert 和其他基于子句的操作
// 示例：repo.Clauses(clause.OnConflict{...}).Create(&record)
func (repo *GormRepo[MOD, CLS]) Clauses(clauses ...clause.Expression) *GormRepo[MOD, CLS] {
	return NewGormRepo[MOD, CLS](repo.db.Clauses(clauses...), (*MOD)(nil), repo.cls)
}

// Clause adds a clause built from column definitions and returns a new GormRepo
// Enables type-safe clause construction using column names
// Example: repo.Clause(func(cls) clause.Expression { return clause.OnConflict{Columns: []clause.Column{{Name: cls.ID.Name()}}} }).Create(&record)
//
// Clause 使用列定义构建子句并返回新的 GormRepo
// 支持使用列名进行类型安全的子句构建
// 示例：repo.Clause(func(cls) clause.Expression { return clause.OnConflict{Columns: []clause.Column{{Name: cls.ID.Name()}}} }).Create(&record)
func (repo *GormRepo[MOD, CLS]) Clause(clauseFunc func(cls CLS) clause.Expression) *GormRepo[MOD, CLS] {
	return repo.Clauses(clauseFunc(repo.cls))
}
