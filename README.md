# Go API Practice

โปรเจ็กต์นี้เป็นจุดเริ่มต้นสำหรับเรียนการสร้าง REST API ด้วย Golang โดยใช้ `Gin`.

ตอนนี้มีตัวอย่างพื้นฐาน 2 ส่วน:

- `GET /health` สำหรับ health check
- CRUD ของ `todos` เพื่อฝึก flow หลักของ API

## สิ่งที่จะได้เรียนจากตัวอย่างนี้

1. การสร้าง route ด้วย `Gin`
2. การรับ path parameter เช่น `:id`
3. การรับ JSON request body และ validate เบื้องต้น
4. การส่ง HTTP status code ที่เหมาะสม
5. การแยกโครงสร้างแบบ `domain / application / transport / repository`

## Run

```bash
rtk go run ./cmd/api
```

API จะรันที่ `http://localhost:8080`

Swagger UI:

```text
http://localhost:8080/swagger/index.html
```

## Project Structure

โครงหลักของ feature `todo` ตอนนี้เป็นแบบนี้:

```text
internal/todo/
├─ domain/
│  ├─ model.go
│  ├─ dto.go
│  └─ errors.go
├─ application/
│  ├─ command/
│  │  └─ service.go
│  └─ query/
│     └─ service.go
├─ transport/
│  └─ http/
│     ├─ handler.go
│     ├─ routes.go
│     ├─ create.go
│     ├─ update.go
│     ├─ delete.go
│     ├─ get.go
│     └─ list.go
└─ repository/
   ├─ interfaces.go
   └─ memory.go
```

หน้าที่ของแต่ละชั้น:

- `domain` เก็บ type กลางของ feature เช่น model, request DTO, และ errors
- `application/command` เก็บ business logic ฝั่งเขียนข้อมูล เช่น create, update, delete
- `application/query` เก็บ business logic ฝั่งอ่านข้อมูล เช่น list, get by id
- `transport/http` รับ request จาก Gin และแปลงเป็น response
- `repository` จัดการการเก็บข้อมูล ตอนนี้ยังเป็น in-memory

## Request Flow

flow หลักของ API ตอนนี้คือ:

```text
HTTP Request -> transport/http -> application -> repository -> response
```

ตัวอย่าง `POST /todos`:

1. route ถูก register ที่ `internal/todo/transport/http/routes.go`
2. request เข้า handler ที่ `internal/todo/transport/http/create.go`
3. handler ส่งต่อไป `internal/todo/application/command/service.go`
4. service validate และเรียก `internal/todo/repository/memory.go`
5. handler คืน `201 Created`

## ทดลองเรียก API

ถ้าจะเริ่มเรียนทีละ endpoint แนะนำเริ่มที่ `create` ก่อน เพราะจะได้เห็นครบทั้ง request body -> transport -> application -> repository -> response

ดู health check:

```bash
curl http://localhost:8080/health
```

ดูรายการ todo:

```bash
curl http://localhost:8080/todos
```

สร้าง todo:

```bash
curl -X POST http://localhost:8080/todos \
  -H "Content-Type: application/json" \
  -d '{"title":"Learn request binding","description":"Read Gin binding and validation examples"}'
```

ดู todo รายตัว:

```bash
curl http://localhost:8080/todos/1
```

แก้ไข todo:

```bash
curl -X PUT http://localhost:8080/todos/2 \
  -H "Content-Type: application/json" \
  -d '{"done":true,"title":"Build CRUD with Gin","description":"Update the first todo resource with richer fields"}'
```

ลบ todo:

```bash
curl -X DELETE http://localhost:8080/todos/2
```

## ลำดับการเรียนต่อที่แนะนำ

1. เข้าใจ `cmd/api/main.go` ว่าทำหน้าที่ bootstrap อย่างเดียว
2. อ่าน flow `router -> transport/http -> application -> repository`
3. เปลี่ยนจาก in-memory store เป็น database จริง เช่น PostgreSQL หรือ MongoDB
4. เพิ่ม middleware เช่น logger, auth, CORS
5. เพิ่ม test สำหรับแต่ละ endpoint

## หมายเหตุ

ตอนนี้ข้อมูลถูกเก็บไว้ใน memory เท่านั้น ถ้าปิดโปรแกรมข้อมูลจะหาย เหมาะสำหรับการฝึกพื้นฐานก่อนต่อยอดไปฐานข้อมูลจริง
