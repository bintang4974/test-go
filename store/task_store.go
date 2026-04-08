package store

import "stability-test-task-api/models"

var tasks = []models.Task{
	{ID: 1, Title: "Learn Go", Done: false},
	{ID: 2, Title: "Build API", Done: false},
}

var nextID = 3

func GetAllTasks() []models.Task {
	return tasks
}

// PERBAIKAN BUG: Kode original mengembalikan pointer ke loop variable `t` (copy),
// yang menjadi invalid setelah setiap iterasi. Diperbaiki dengan mengembalikan &tasks[i].
func GetTaskByID(id int) *models.Task {
	for i := range tasks {
		if tasks[i].ID == id {
			return &tasks[i]
		}
	}
	return nil
}

// Peningkatan: auto-increment ID daripada mengandalkan caller untuk set-nya
func AddTask(title string) models.Task {
	task := models.Task{
		ID:    nextID,
		Title: title,
		Done:  false,
	}
	nextID++
	tasks = append(tasks, task)
	return task
}

func UpdateTask(id int, title string, done bool) *models.Task {
	for i := range tasks {
		if tasks[i].ID == id {
			if title != "" {
				tasks[i].Title = title
			}
			tasks[i].Done = done
			return &tasks[i]
		}
	}
	return nil
}

func DeleteTask(id int) bool {
	for i, t := range tasks {
		if t.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			return true
		}
	}
	return false
}
