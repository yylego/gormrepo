//go:build gormcngen_generate || generate

package models

import (
	"reflect"
	"testing"

	"github.com/yylego/gormcngen"
	"github.com/yylego/osexistpath/osmustexist"
	"github.com/yylego/runpath/runtestpath"
	"gorm.io/gorm"
)

//go:generate go test -run ^TestGenerateModels$ -tags=gormcngen_generate
func TestGenerateModels(t *testing.T) {
	// Get absolute path to target file (models.gen.go)
	absPath := osmustexist.FILE(runtestpath.SrcPath(t))
	t.Log(absPath)

	// Group the columns of embedded structs, e.g. cls.Contact.Phone
	// 内嵌结构体的列按字段名分组，例如 cls.Contact.Phone
	options := gormcngen.NewOptions().WithNestedColumns(true)

	// Define models to process
	models := []any{
		&Student{},
		&Coach{},
	}

	// Create config and generate
	cfg := gormcngen.NewConfigs(models, options, absPath)
	// Name the groups, so Student and Coach share the same column types
	// 给分组起名字，Student 和 Coach 就共用同一个列类型
	cfg.WithNestedTypeNames(map[reflect.Type]string{
		reflect.TypeFor[gorm.Model](): "ModelColumns",
		reflect.TypeFor[Contact]():    "ContactColumns",
	})
	cfg.WithGoBuildDirective(gormcngen.DirectiveSkipGenerate)
	cfg.Gen()
}
