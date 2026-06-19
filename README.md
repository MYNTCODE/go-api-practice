# Go API Practice

โปรเจกต์ตัวอย่างสำหรับฝึกการเขียน REST API ด้วยภาษา Go และ `Gin` โดยใช้ feature `todo` เป็นตัวอย่างหลักของการออกแบบ flow ตั้งแต่ HTTP layer ไปจนถึง repository

## Overview

สิ่งที่มีในโปรเจกต์ตอนนี้:

- `GET /health` สำหรับ health check
- Todo CRUD ครบชุด: create, list, get by id, update, delete
- Swagger UI สำหรับดูเอกสาร API
- โครงสร้างแยกชั้นแบบ `domain / application / transport / repository`

โปรเจกต์นี้เหมาะกับการฝึก:

- การออกแบบ route และ handler ด้วย `Gin`
- การ bind JSON request
- การแยก business logic ออกจาก HTTP layer
- การจัดการ error และ HTTP status code
- การวางโครงสร้าง backend ให้ขยายต่อไป database จริงได้ง่าย

## Tech Stack

- Go `1.25`
- `gin-gonic/gin`
- `swaggo/gin-swagger`

## Run

```bash
rtk go run ./cmd/api
```

เมื่อรันแล้ว API จะเปิดที่:

```text
http://localhost:8080
```

Swagger UI:

```text
http://localhost:8080/swagger/index.html
```

## Available Endpoints

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/health` | ตรวจสอบว่า service ทำงานอยู่ |
| `GET` | `/todos` | ดึงรายการ todo ทั้งหมด |
| `GET` | `/todos/:id` | ดึง todo ตาม id |
| `POST` | `/todos` | สร้าง todo ใหม่ |
| `PUT` | `/todos/:id` | แก้ไข todo เดิม |
| `DELETE` | `/todos/:id` | ลบ todo |

## Example Requests

Health check:

```bash
curl http://localhost:8080/health
```

List todos:

```bash
curl http://localhost:8080/todos
```

Create todo:

```bash
curl -X POST http://localhost:8080/todos \
  -H "Content-Type: application/json" \
  -d '{"title":"Learn Gin","description":"Practice request binding and CRUD flow"}'
```

Get todo by id:

```bash
curl http://localhost:8080/todos/1
```

Update todo:

```bash
curl -X PUT http://localhost:8080/todos/1 \
  -H "Content-Type: application/json" \
  -d '{"title":"Learn Gin deeply","description":"Refine transport and application layers","done":true}'
```

Delete todo:

```bash
curl -X DELETE http://localhost:8080/todos/1
```

## Project Structure

```text
cmd/api/main.go                 # application bootstrap
internal/http/                  # shared HTTP utilities and health route
internal/todo/
  domain/                       # entities, DTOs, domain errors
  application/command/          # write use cases
  application/query/            # read use cases
  transport/http/               # handlers and route registration
  repository/                   # repository contracts and in-memory implementation
docs/                           # generated Swagger docs
```

## Request Flow

ตัวอย่าง flow ของ `POST /todos`

```text
HTTP Request
-> route
-> transport/http handler
-> application service
-> repository
-> HTTP response
```

แนวคิดของโครงสร้างนี้คือให้แต่ละ layer รับผิดชอบงานของตัวเองชัดเจน:

- `transport/http` รับ request และคืน response
- `application` จัดการ use case และ business logic
- `repository` จัดการการเข้าถึงข้อมูล
- `domain` เก็บ model และกติกากลางของ feature

## Current Limitations

- ใช้ in-memory repository ดังนั้นข้อมูลจะหายเมื่อปิดโปรแกรม
- ยังไม่มี authentication
- ยังไม่มี database จริง

## Next Improvements

- เปลี่ยน repository จาก memory เป็น PostgreSQL หรือ MongoDB
- เพิ่ม middleware เช่น logging, CORS, auth
- เพิ่ม test ครอบคลุม endpoint มากขึ้น
- แยก config เช่น port และ environment ออกจากโค้ด
