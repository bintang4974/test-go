package handlers

import (
	"strconv"
	"strings"

	"stability-test-task-api/store"

	"github.com/gofiber/fiber/v2"
)

func GetTasks(c *fiber.Ctx) error {
	tasks := store.GetAllTasks()
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data": tasks,
	})
}

func GetTask(c *fiber.Ctx) error {
	idParam := c.Params("id")

	// PERBAIKAN BUG: Kode original mengabaikan error dari Atoi — ID invalid (misal "abc")
	// akan diam-diam menjadi 0, dan API akan mencari task dengan ID 0.
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid task id",
		})
	}

	task := store.GetTaskByID(id)

	// PERBAIKAN BUG: Kode original mengembalikan 200 OK ketika task tidak ditemukan.
	// Perilaku yang benar adalah 404 Not Found.
	if task == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "task not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data": task,
	})
}

func CreateTask(c *fiber.Ctx) error {
	// PERBAIKAN BUG: Kode original melempar raw parse error langsung ke Fiber tanpa
	// mengembalikan status code 400 yang tepat. Juga tidak ada validasi untuk title kosong.
	var body struct {
		Title string `json:"title"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	// Peningkatan: validasi input — title harus tidak kosong/whitespace
	if strings.TrimSpace(body.Title) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "title is required and cannot be empty",
		})
	}

	// PERBAIKAN BUG: Kode original membiarkan caller set ID, artinya ID duplikat
	// dimungkinkan. Sekarang ID di-auto-assign oleh store.
	task := store.AddTask(strings.TrimSpace(body.Title))

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "task created",
		"data":    task,
	})
}

// Peningkatan: endpoint PUT /tasks/:id baru untuk update task
func UpdateTask(c *fiber.Ctx) error {
	idParam := c.Params("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid task id",
		})
	}

	var body struct {
		Title string `json:"title"`
		Done  bool   `json:"done"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	task := store.UpdateTask(id, strings.TrimSpace(body.Title), body.Done)
	if task == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "task not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "task updated",
		"data":    task,
	})
}

func DeleteTask(c *fiber.Ctx) error {
	idParam := c.Params("id")

	// PERBAIKAN BUG: Kode original mengabaikan Atoi error; ID invalid diam-diam menjadi 0.
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid task id",
		})
	}

	// PERBAIKAN BUG: Kode original selalu mengembalikan 200 bahkan jika task tidak ada.
	// Sekarang mengembalikan 404 jika task tidak ditemukan.
	deleted := store.DeleteTask(id)
	if !deleted {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "task not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "task deleted",
	})
}
