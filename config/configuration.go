package config

import (
	"go-gorm-demo1/models"

	"gorm.io/gen"
)

func main() {

	g := gen.NewGenerator(gen.Config{
		OutPath:       "../dal",
		Mode:          gen.WithDefaultQuery | gen.WithQueryInterface,
		FieldNullable: true,
	})

	g.UseDB(models.DB)

	g.ApplyBasic(models.User{}, models.Customer{}, models.Bank{})
	g.ApplyInterface(models.User{}, models.Customer{}, models.Bank{})

	g.Execute()
}
