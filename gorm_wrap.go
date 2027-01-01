package gormrepo

import (
	"reflect"
	"strings"

	"github.com/pkg/errors"
	"github.com/yylego/gormcnm"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// GormWrap mirrors the GORM methods with the column definitions, each one returns *gorm.DB as GORM does
// It keeps to what GORM itself has, so the code reads the same as GORM code
// What GORM does not have is left out on purpose: keeping each extra in two places costs too much
// The extras (FindWithOrdering / FindWithPagingAndCount / ScanOne / ScanList and the (T, error) returns) live in GormRepo
// A GORM method not mirrored here, such as Count / Pluck / Scan, remains in reach: invoke it on the *gorm.DB from Where
//
// GormWrap 照着 GORM 官方的方法提供带列定义的版本，返回值和 GORM 一样是 *gorm.DB
// 它只对应 GORM 自身的能力，写出来跟原生 GORM 代码一个手感
// 官方没有的能力这里一律不提供：同一个便利在两处各维护一份太费劲
// 额外的便利（FindWithOrdering / FindWithPagingAndCount / ScanOne / ScanList，以及返回 (结果, error)）都放在 GormRepo
// 这里没对应的 GORM 方法（如 Count / Pluck / Scan），用 Where 拿到 *gorm.DB 后直接调用
type GormWrap[MOD any, CLS any] struct {
	db  *gorm.DB // Database connection // 数据库连接
	cls CLS      // Column definitions // 列定义
}

// NewGormWrap creates a new GormWrap instance with database connection and column definitions
// The MOD param is used to deduce the type, its value is not used
// Conditions on db remain in effect, and Session keeps those added in one operation from leaking into the next
//
// NewGormWrap 使用数据库连接和列定义创建新的 GormWrap 实例
// MOD 参数用于类型推断，其值不使用
// db 上已有的条件一直有效；Session 让每次操作追加的条件只在当次生效，不会带到下一次
func NewGormWrap[MOD any, CLS any](db *gorm.DB, _ *MOD, cls CLS) *GormWrap[MOD, CLS] {
	return &GormWrap[MOD, CLS]{
		db:  db.Session(&gorm.Session{}),
		cls: cls,
	}
}

// First finds the first record matching the where condition
// Returns *gorm.DB; inspect its .Error field to check errors
//
// First 查找符合 where 条件的第一条记录
// 返回 *gorm.DB 以便通过 .Error 字段检查错误
func (wrap *GormWrap[MOD, CLS]) First(where func(db *gorm.DB, cls CLS) *gorm.DB, dest *MOD) *gorm.DB {
	return where(wrap.db, wrap.cls).First(dest)
}

// Where applies the where condition and returns the gorm.DB to enable chaining
// Use this to access custom operations outside GormWrap's methods
//
// Where 加上 where 条件并返回 gorm.DB 以便链式调用
// 当需要 GormWrap 未提供的自定义操作时使用
func (wrap *GormWrap[MOD, CLS]) Where(where func(db *gorm.DB, cls CLS) *gorm.DB) *gorm.DB {
	return where(wrap.db, wrap.cls)
}

// Find fills the dest slice with records matching the where condition
// Inspect the returned *gorm.DB's .Error field to check errors
//
// Find 检索所有符合 where 条件的记录到 dest 切片
// 返回 *gorm.DB 以便通过 .Error 字段检查错误
func (wrap *GormWrap[MOD, CLS]) Find(where func(db *gorm.DB, cls CLS) *gorm.DB, dest *[]*MOD) *gorm.DB {
	return where(wrap.db, wrap.cls).Find(dest)
}

// Update changes one column in records matching the where condition
// Uses newValue to give the column name and the value
//
// Update 更新符合 where 条件的记录的单个列
// 使用 newValue 指定列名和值
func (wrap *GormWrap[MOD, CLS]) Update(where func(db *gorm.DB, cls CLS) *gorm.DB, newValue func(cls CLS) (string, any)) *gorm.DB {
	return where(wrap.db, wrap.cls).Model(new(MOD)).Update(newValue(wrap.cls))
}

// Updates changes multiple columns in records matching the where condition
// Uses newValues to give the column-value pairs
//
// Updates 更新符合 where 条件的记录的多个列
// 使用 newValues 指定列值对
func (wrap *GormWrap[MOD, CLS]) Updates(where func(db *gorm.DB, cls CLS) *gorm.DB, newValues func(cls CLS) map[string]any) *gorm.DB {
	return where(wrap.db, wrap.cls).Model(new(MOD)).Updates(newValues(wrap.cls))
}

// UpdatesM accepts ColumnValueMap to update multiple columns without explicit AsMap() conversion
// M = Map, the new values come as a ColumnValueMap
// Usage: wrap.UpdatesM(where, func(cls CLS) gormcnm.ColumnValueMap { return cls.Kw(cls.Name.Kv("x"))... })
//
// UpdatesM 使用 ColumnValueMap 更新多列，提供流畅的 API，无需调用 AsMap()
// M = Map，新值用 ColumnValueMap 来传
// 用法：wrap.UpdatesM(where, func(cls CLS) gormcnm.ColumnValueMap { return cls.Kw(cls.Name.Kv("x"))... })
func (wrap *GormWrap[MOD, CLS]) UpdatesM(where func(db *gorm.DB, cls CLS) *gorm.DB, newValues func(cls CLS) gormcnm.ColumnValueMap) *gorm.DB {
	return wrap.Updates(where, func(cls CLS) map[string]any {
		return newValues(cls).AsMap()
	})
}

// UpdatesO uses the object's primary key to locate records and takes updated values from ColumnValueMap
// O = Object, GORM locates the record with the object's primary key
// A zero primary key gets an error, see checkUpdatesPK
//
// UpdatesO 使用主键作为条件更新对象，使用 ColumnValueMap 指定更新值
// O = Object，GORM 用 object 的主键定位要更新的记录
// 主键为零值时返回错误，原因见 checkUpdatesPK
func (wrap *GormWrap[MOD, CLS]) UpdatesO(object *MOD, newValues func(cls CLS) gormcnm.ColumnValueMap) *gorm.DB {
	if err := checkUpdatesPK(wrap.db, object); err != nil {
		return wrap.failed(err)
	}
	return wrap.db.Model(object).Updates(newValues(wrap.cls).AsMap())
}

// UpdatesOW updates object using combined conditions: primary key from object plus where clause
// O = Object, W = Where: a record is changed just when the object's primary key and the where condition both match
// A zero primary key gets an error, see checkUpdatesPK
//
// Take care with OR conditions: GORM itself adds no parentheses when it appends the primary key,
// so db.Where(a).Or(b) becomes a OR b AND id = 1, and each row matching a gets changed. A scope holding .Or() gives the same SQL
// We recommend Qx from gormcnm: db.Scopes(gormcnm.Qx(cls.Name.Eq("a")).OR(gormcnm.Qx(cls.Name.Eq("b"))).Scope()) gives (a OR b) AND id = 1
// OR adds the parentheses itself, and a misspelled cls field or a value of the wrong type fails at compile time
// When writing the SQL by hand, put the parentheses in the string: db.Where("(name = ? OR name = ?)", "a", "b"). The names in it go unchecked
// At present we choose to keep this the same as GORM: adding the parentheses in here means one more db.Where(...) around where,
// which takes just the conditions and drops the Select and Unscoped set in where
//
// UpdatesOW 使用组合条件更新对象：object 的主键加上 where 子句
// O = Object，W = Where，object 的主键和 where 条件都符合才会更新
// 主键为零值时返回错误，原因见 checkUpdatesPK
//
// 使用“或者”条件时要留意：GORM 追加主键时原本就不加括号，
// db.Where(a).Or(b) 会变成 a OR b AND id = 1，符合 a 的每一行都会被改掉；把 .Or() 写在 scope 里，SQL 也一样
// 推荐用 gormcnm 的 Qx：db.Scopes(gormcnm.Qx(cls.Name.Eq("a")).OR(gormcnm.Qx(cls.Name.Eq("b"))).Scope()) 得到 (a OR b) AND id = 1
// OR 会自动加括号，而且 cls 的字段名写错、值的类型不对，编译时就能发现
// 手写 SQL 时把括号写在字符串里：db.Where("(name = ? OR name = ?)", "a", "b")，只是字符串里的列名没有检查
// 目前决定保持跟 GORM 一样：替调用方加括号，就要在 where 外面再套一层 db.Where(...)，
// 它只取条件，会丢掉 where 里写的 Select 和 Unscoped
func (wrap *GormWrap[MOD, CLS]) UpdatesOW(object *MOD, where func(db *gorm.DB, cls CLS) *gorm.DB, newValues func(cls CLS) gormcnm.ColumnValueMap) *gorm.DB {
	if err := checkUpdatesPK(wrap.db, object); err != nil {
		return wrap.failed(err)
	}
	return where(wrap.db, wrap.cls).Model(object).Updates(newValues(wrap.cls).AsMap())
}

// checkUpdatesPK rejects an object with a zero value in its primary key
// On updates GORM leaves each zero field out of the WHERE, and the rest matches more rows:
// with the composite key (team_id, member_id), an object holding just team_id = 1 changes the whole team
//
// checkUpdatesPK 拒绝主键里有零值的对象
// 更新时 GORM 会把主键里的零值逐个从 WHERE 里去掉，剩下的条件会匹配到更多行：
// 联合主键是 (team_id, member_id) 时，只填 team_id = 1 的对象会改到整个 team
func checkUpdatesPK(db *gorm.DB, object any) error {
	zeroNames, _, err := findZeroPKs(db, object)
	if err != nil {
		return err
	}
	if len(zeroNames) > 0 {
		return errors.Wrapf(gorm.ErrPrimaryKeyRequired, "%s is zero", strings.Join(zeroNames, ", "))
	}
	return nil
}

// checkDeletePK rejects an object with the whole primary key at zero
// On deletes GORM leaves the key out of the WHERE just when each field of it is zero. With one field set it uses the complete key,
// zeros included, so (team_id, member_id) = (1, 0) locates that one row
//
// checkDeletePK 拒绝主键全为零值的对象
// 删除时，只有主键的每个字段都是零值，GORM 才会把主键从 WHERE 里去掉；只要填了其中一个，就带着整组主键去找，
// 零值也算在内，所以 (team_id, member_id) = (1, 0) 能准确定位到那一行
func checkDeletePK(db *gorm.DB, object any) error {
	zeroNames, count, err := findZeroPKs(db, object)
	if err != nil {
		return err
	}
	if len(zeroNames) == count {
		return errors.Wrapf(gorm.ErrPrimaryKeyRequired, "%s is zero", strings.Join(zeroNames, ", "))
	}
	return nil
}

// findZeroPKs gives the names of the primary key fields holding zero values, and the count of the primary key fields
// Errors about the key wrap gorm.ErrPrimaryKeyRequired, so callers check them with errors.Is
//
// findZeroPKs 返回主键里值为零的字段名，以及主键一共有几个字段
// 跟主键有关的错误都包着 gorm.ErrPrimaryKeyRequired，调用方用 errors.Is 判断
func findZeroPKs(db *gorm.DB, object any) ([]string, int, error) {
	if reflect.ValueOf(object).IsNil() {
		return nil, 0, gorm.ErrInvalidValue // The same error db.Delete gives on a nil object // 跟 db.Delete 传空对象时的错误相同
	}
	stmt := &gorm.Statement{
		DB: db,
	}
	if err := stmt.Parse(object); err != nil {
		return nil, 0, err
	}
	if len(stmt.Schema.PrimaryFields) == 0 {
		return nil, 0, errors.Wrapf(gorm.ErrPrimaryKeyRequired, "%s has no primary key", stmt.Schema.Name)
	}
	objectValue := reflect.Indirect(reflect.ValueOf(object))
	var zeroNames []string
	for _, field := range stmt.Schema.PrimaryFields {
		if _, isZero := field.ValueOf(db.Statement.Context, objectValue); isZero {
			zeroNames = append(zeroNames, field.Name)
		}
	}
	return zeroNames, len(stmt.Schema.PrimaryFields), nil
}

// failed returns a session carrying the error, reported through .Error as GORM does
// failed 返回带着错误的会话，跟 GORM 一样通过 .Error 报告错误
func (wrap *GormWrap[MOD, CLS]) failed(err error) *gorm.DB {
	db := wrap.db.Session(&gorm.Session{})
	_ = db.AddError(err) // AddError returns the same error that .Error holds // AddError 返回的就是 .Error 里的错误
	return db
}

// Invoke executes a custom operation using the database connection and column definitions
// Returns *gorm.DB to check errors and enable chaining
//
// Invoke 使用数据库连接和列定义执行自定义操作
// 返回 *gorm.DB 以便检查错误和链式调用
func (wrap *GormWrap[MOD, CLS]) Invoke(run func(db *gorm.DB, cls CLS) *gorm.DB) *gorm.DB {
	return run(wrap.db, wrap.cls)
}

// Create inserts a new record into the database
// Inspect .Error on the returned *gorm.DB to check the insert result
//
// Create 向数据库插入一条新记录
// 返回 *gorm.DB 以便通过 .Error 字段检查错误
func (wrap *GormWrap[MOD, CLS]) Create(object *MOD) *gorm.DB {
	return wrap.db.Create(object)
}

// Creates inserts multiple records into the database in batch
// Returns *gorm.DB with the batch operation's error in .Error
// Takes the address of the slice, as db.Create(&users) does in GORM: with clause.Returning GORM rewrites the slice
// into the records the database returned, e.g. with OnConflict DoNothing the slice shrinks to the inserted records
//
// Creates 批量向数据库插入多条记录
// 返回 *gorm.DB 以便通过 .Error 字段检查错误
// 参数是切片的地址，跟 GORM 的 db.Create(&users) 一致：搭配 clause.Returning 时 GORM 会把切片改写成数据库返回的记录，
// 例如再配上 OnConflict DoNothing，切片就缩成实际插入的那几条
func (wrap *GormWrap[MOD, CLS]) Creates(objects *[]*MOD) *gorm.DB {
	return wrap.db.Create(objects)
}

// CreateInBatches limits each insert batch to reduce database load and RAM use
// The returned *gorm.DB exposes errors through its .Error field
// Takes the slice itself, as GORM does, and its length does not change
// With OnConflict DoNothing plus clause.Returning, GORM writes the inserted records from the front of each batch and leaves the rest as it was,
// so the slice can end up with the same record twice: do not read it, and use Creates when the inserted records are wanted
//
// CreateInBatches 分批插入记录以减少数据库和内存压力
// 返回 *gorm.DB 以便通过 .Error 字段检查错误
// 参数是切片本身，跟 GORM 一致，切片长度不变
// OnConflict DoNothing 搭配 clause.Returning 时，GORM 把实际插入的记录从每批的开头依次写回，后面的位置保持原样，
// 同一条记录可能出现两次：这时不要再读这个切片，要拿到实际插入的记录请用 Creates
func (wrap *GormWrap[MOD, CLS]) CreateInBatches(objects []*MOD, batchSize int) *gorm.DB {
	return wrap.db.CreateInBatches(objects, batchSize)
}

// Save attempts an update when the primary key is nonzero and inserts when it is zero
// Without explicit Select, an update that reports no error and affects zero rows falls back to an insert
// The fallback can update a record outside the WHERE conditions on a PK conflict. Use UpdatesOW to enforce those conditions.
//
// Save 在主键非零时尝试更新，在主键为零时创建记录
// 未显式指定 Select 时，更新未报错且影响零行会回退为创建记录
// 回退时遇到主键冲突，可能更新 WHERE 范围外的记录。需要限制更新范围时用 UpdatesOW。
func (wrap *GormWrap[MOD, CLS]) Save(object *MOD) *gorm.DB {
	return wrap.db.Save(object)
}

// Saves invokes GORM's batch creation path with the supplied slice
// Uses OnConflict{UpdateAll: true} when no ON CONFLICT clause is set
// Takes the address of the slice, same as Creates
//
// Saves 使用给定切片调用 GORM 的批量创建流程
// 未设置 ON CONFLICT 子句时，使用 OnConflict{UpdateAll: true}
// 参数是切片的地址，跟 Creates 一致
func (wrap *GormWrap[MOD, CLS]) Saves(objects *[]*MOD) *gorm.DB {
	return wrap.db.Save(objects)
}

// Delete deletes the given record using its primary key
// A zero primary key gets an error, see checkDeletePK
//
// Delete 使用主键删除给定记录
// 主键为零值时返回错误，原因见 checkDeletePK
func (wrap *GormWrap[MOD, CLS]) Delete(object *MOD) *gorm.DB {
	if err := checkDeletePK(wrap.db, object); err != nil {
		return wrap.failed(err)
	}
	return wrap.db.Delete(object)
}

// DeleteW deletes records matching the where condition
// W = Where, uses where condition instead of object primary key
//
// DeleteW 删除符合 where 条件的记录
// W = Where，使用 where 条件而不是对象主键
func (wrap *GormWrap[MOD, CLS]) DeleteW(where func(db *gorm.DB, cls CLS) *gorm.DB) *gorm.DB {
	// GORM Delete needs valid instance, not nil, otherwise gets ErrInvalidValue
	// GORM Delete 需要有效实例，不能为 nil，否则报 ErrInvalidValue 错误
	return where(wrap.db, wrap.cls).Delete(new(MOD))
}

// DeleteOW combines the given object with an extra where condition when deleting
// O = Object, W = Where: the object is deleted just when it meets the where condition too
// Group OR conditions in where, see UpdatesOW
// A zero primary key gets an error, see checkDeletePK
//
// DeleteOW 删除给定对象并附加 where 条件
// O = Object，W = Where，对象同时符合 where 条件才会删除
// “或者”条件需要在 where 里自己括成一组，写法见 UpdatesOW
// 主键为零值时返回错误，原因见 checkDeletePK
func (wrap *GormWrap[MOD, CLS]) DeleteOW(object *MOD, where func(db *gorm.DB, cls CLS) *gorm.DB) *gorm.DB {
	if err := checkDeletePK(wrap.db, object); err != nil {
		return wrap.failed(err)
	}
	return where(wrap.db, wrap.cls).Delete(object)
}

// Unscoped disables soft-delete scope and returns a new GormWrap
// Enables permanent deletion via method chaining: wrap.Unscoped().DeleteW(...)
//
// Unscoped 禁用软删除作用域并返回新的 GormWrap
// 通过方法链实现永久删除：wrap.Unscoped().DeleteW(...)
func (wrap *GormWrap[MOD, CLS]) Unscoped() *GormWrap[MOD, CLS] {
	return NewGormWrap[MOD, CLS](wrap.db.Unscoped(), (*MOD)(nil), wrap.cls)
}

// Clauses adds clauses to the database and returns a new GormWrap
// Supports clause-based operations, including upserts, via method chaining
// Example: wrap.Clauses(clause.OnConflict{...}).Create(&record)
//
// Clauses 向数据库添加子句并返回新的 GormWrap
// 通过方法链支持 upsert 和其他基于子句的操作
// 示例：wrap.Clauses(clause.OnConflict{...}).Create(&record)
func (wrap *GormWrap[MOD, CLS]) Clauses(clauses ...clause.Expression) *GormWrap[MOD, CLS] {
	return NewGormWrap[MOD, CLS](wrap.db.Clauses(clauses...), (*MOD)(nil), wrap.cls)
}

// Clause adds a clause built from column definitions and returns a new GormWrap
// Enables type-safe clause construction using column names
// Example: wrap.Clause(func(cls) clause.Expression { return clause.OnConflict{Columns: cls.ClauseColumns(cls.ID)} }).Create(&record)
//
// Clause 使用列定义构建子句并返回新的 GormWrap
// 支持使用列名进行类型安全的子句构建
// 示例：wrap.Clause(func(cls) clause.Expression { return clause.OnConflict{Columns: cls.ClauseColumns(cls.ID)} }).Create(&record)
func (wrap *GormWrap[MOD, CLS]) Clause(clauseFunc func(cls CLS) clause.Expression) *GormWrap[MOD, CLS] {
	return wrap.Clauses(clauseFunc(wrap.cls))
}
