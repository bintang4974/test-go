# Stability Team — Task Manager API

Repositori ini berisi implementasi sederhana Task Manager API yang dibangun menggunakan Go dan Fiber. Proyek ini merupakan bagian dari technical test untuk posisi Fullstack Developer Intern (Stability Team).


## Tech Stack

- Go 1.24
- Fiber v2 — HTTP framework
- In-memory storage — data disimpan di memori, tidak perlu database


## Cara Menjalankan

# Install dependencies
go mod tidy

# Jalankan server
go run main.go

Server akan berjalan di `http://localhost:3000`


## Endpoints

| Method | Endpoint      | Deskripsi            |
|--------|---------------|----------------------|
| GET    | /tasks        | Ambil semua task     |
| GET    | /tasks/:id    | Ambil task by ID     |
| POST   | /tasks        | Buat task baru       |
| PUT    | /tasks/:id    | Update task *(baru)* |
| DELETE | /tasks/:id    | Hapus task           |


## Bug yang Ditemukan dan Cara Memperbaikinya

Setelah menelusuri source code, saya menemukan beberapa bug yang cukup signifikan. Berikut penjelasannya satu per satu.


### Bug 1 — Status Code Salah di GetTask saat Task Tidak Ditemukan

File: handlers/task_handler.go

Ketika client meminta task dengan ID yang tidak ada, API tetap merespons dengan 200 OK. Padahal secara konvensi HTTP, kondisi "data tidak ditemukan" seharusnya mengembalikan 404 Not Found.

Kode asli:
```go
if task == nil {
    return c.Status(200).JSON(fiber.Map{
        "error": "task not found",
    })
}
```

Masalahnya, client yang mengecek status code akan menganggap request berhasil, padahal datanya tidak ada. Ini bisa menyebabkan bug di sisi frontend yang susah dilacak.

**Perbaikan:** Ubah status code menjadi 404 Not Found.
```go
if task == nil {
    return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
        "error": "task not found",
    })
}
```


### Bug 2 — DeleteTask Selalu Berhasil Meski Task Tidak Ada

**File:** handlers/task_handler.go

Endpoint DELETE /tasks/:id selalu mengembalikan respons sukses, bahkan ketika task yang diminta untuk dihapus tidak ditemukan.

Kode asli:
```go
store.DeleteTask(id)
return c.JSON(fiber.Map{"message": "deleted"})
```

Client tidak mendapatkan informasi yang akurat — apakah task benar-benar berhasil dihapus, atau memang tidak pernah ada.

Perbaikan: Fungsi store.DeleteTask diubah agar mengembalikan bool. Jika task tidak ditemukan, handler mengembalikan 404 Not Found.
```go
deleted := store.DeleteTask(id)
if !deleted {
    return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
        "error": "task not found",
    })
}
return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "task deleted"})
```


### Bug 3 — Error strconv.Atoi Dibiarkan Tanpa Penanganan

File: handlers/task_handler.go

Di handler GetTask dan DeleteTask, hasil konversi ID dari string ke integer tidak dicek errornya.

Kode asli:
```go
id, _ := strconv.Atoi(idParam)
```

Kalau client mengirim request seperti GET /tasks/abc, maka id akan menjadi 0 secara diam-diam. API akan mencari task dengan ID 0 yang tentu tidak ada, dan hasilnya jadi membingungkan.

Perbaikan: Error dari Atoi sekarang dicek, dan jika ID tidak valid, API langsung mengembalikan 400 Bad Request.
```go
id, err := strconv.Atoi(idParam)
if err != nil {
    return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
        "error": "invalid task id",
    })
}
```


### Bug 4 — Pointer ke Loop Variable di GetTaskByID

File: store/task_store.go

Kode asli:
```go
for _, t := range Tasks {
    if t.ID == id {
        return &t
    }
}
```


Perbaikan: Iterasi menggunakan index agar pointer yang dikembalikan benar-benar menunjuk ke elemen di dalam slice.
```go
for i := range tasks {
    if tasks[i].ID == id {
        return &tasks[i]
    }
}
```


### Bug 5 — CreateTask Tidak Ada Validasi dan Error Handling yang Benar

File: handlers/task_handler.go

Ada dua masalah sekaligus di handler ini. Pertama, ketika body request tidak valid, error langsung di return tanpa set status code Fiber bisa merespons dengan 500 Internal Server Error yang tidak informatif. Kedua, client bisa mengirim field id sendiri di body, sehingga bisa terjadi duplikasi ID.

Kode asli:
```go
var task models.Task
if err := c.BodyParser(&task); err != nil {
    return err // tidak ada status code
}
store.AddTask(task) // id bisa diset bebas oleh client
return c.JSON(task) // seharusnya 201, bukan 200
```

Perbaikan:
- Error parsing body sekarang mengembalikan 400 Bad Request dengan pesan yang jelas.
- ID tidak lagi bisa diset oleh client ID di generate otomatis oleh store dengan auto increment.
- Validasi ditambahkan agar title tidak boleh kosong atau hanya berisi spasi.
- Respons berhasil menggunakan 201 Created.


## Improvement yang Ditambahkan

### 1. Endpoint Baru: PUT /tasks/:id untuk Update Task

Saya menambahkan endpoint update karena tanpa ini API terasa tidak lengkap. Tidak ada cara untuk mengubah judul task atau menandai task sebagai selesai

Request body:
```json
{
  "title": "Judul baru",
  "done": true
}
```

Respons sukses:
```json
{
  "message": "task updated",
  "data": {
    "id": 1,
    "title": "Judul baru",
    "done": true
  }
}
```

### 2. Input Validation untuk CreateTask

Sebelumnya tidak ada validasi sama sekali title bisa dikirim kosong atau hanya berisi spasi dan API tetap menerimanya. Sekarang API akan menolak request tersebut dengan 400 Bad Request.

### 3. Konsistensi Format Respons

Semua respons kini mengikuti format yang konsisten:

```json
{ "data": { ... } }
{ "message": "...", "data": { ... } }
{ "error": "..." }
```

Format yang konsisten membuat client lebih mudah memproses semua respons secara seragam tanpa perlu penanganan khusus per endpoint.

