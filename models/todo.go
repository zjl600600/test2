package models

import (
	"bubble/dao"
)

// Todo Model
type Todo struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Status bool   `json:"status"`
}

// CreateATodo 创建todo
func CreateATodo(todo *Todo) error {
	return dao.DB.Create(todo).Error
}

// GetAllTodo 查所有
func GetAllTodo() ([]*Todo, error) {
	var todoList []*Todo
	err := dao.DB.Find(&todoList).Error
	return todoList, err
}

// GetATodo 查单个
func GetATodo(id string) (*Todo, error) {
	var todo Todo
	err := dao.DB.Where("id = ?", id).First(&todo).Error
	return &todo, err
}

// UpdateATodo 更新
func UpdateATodo(todo *Todo) error {
	return dao.DB.Save(todo).Error
}

// DeleteATodo 删除
func DeleteATodo(id string) error {
	return dao.DB.Where("id = ?", id).Delete(&Todo{}).Error
}

// GetTodoList 分页 + 搜索
func GetTodoList(page int, size int, keyword string) ([]*Todo, int64, error) {
	var todoList []*Todo
	var total int64

	query := dao.DB.Model(&Todo{}).Where("title LIKE ?", "%"+keyword+"%")
	query.Count(&total)
	err := query.Limit(size).Offset((page - 1) * size).Order("id desc").Find(&todoList).Error

	return todoList, total, err
}
