package main

import (
	"context"
	"fmt"
	"go-gorm-demo1/dal"
	"go-gorm-demo1/models"

	"gorm.io/gen"
)

type Querier interface {
	// SELECT * FROM @@table WHERE id=@id
	GetByID(id int) (gen.T, error) // GetByID query data by id and return it as *struct*

	// GetByRoles query data by roles and return it as *slice of pointer*
	//   (The below blank line is required to comment for the generated method)
	//
	// SELECT * FROM @@table WHERE role IN @rolesName
	GetByRoles(rolesName ...string) ([]*gen.T, error)

	// InsertValue insert value
	//
	// INSERT INTO @@table (name, age) VALUES (@name, @age)
	InsertValue(name string, age int) error
}

func main() {

	//插入数据
	/*
		user := &models.User{
			Name:     "Jinzhu",
			Age:      18,
			AddTime:  time.Now(),
			Birthday: time.Now(),
		}
		result := models.DB.Create(user)
	*/

	//批量插入数据
	/*
		users := []*models.User{
			{Name: "Jackson", Age: 19, Birthday: time.Now(), AddTime: time.Now()},
			{Name: "lili", Age: 20, Birthday: time.Now(), AddTime: time.Now()},
		}
		result := models.DB.Create(users)

		if result.Error != nil {
			fmt.Println(result.Error)
		} else {
			fmt.Printf("插入主键=%v，返回记录数=%v", users, result.RowsAffected)
		}
	*/

	// user := models.User{}
	// //models.DB.Find(&user, 1)
	// models.DB.First(&user, 2)

	// fmt.Println(user)
	// fmt.Println("测试插入数据")

	// g := gen.NewGenerator(gen.Config{
	// 	OutPath:       "./dal",
	// 	Mode:          gen.WithDefaultQuery | gen.WithQueryInterface,
	// 	FieldNullable: true,
	// })

	// g.UseDB(models.DB)

	// g.ApplyBasic(models.User{}, models.Bank{}, models.Customer{})

	// g.Execute()

	query := dal.Use(models.DB)
	cxt := context.Background()

	u := query.User
	userDal := u.WithContext(cxt)
	user, _ := userDal.Where(u.Id.Eq(1)).First()
	user2, _ := userDal.Where(u.Id.Eq(2)).First()

	users, _, _ := userDal.FindByPage(1, 20)
	fmt.Println(user)
	fmt.Println(user2)

	fmt.Println(users)

}
