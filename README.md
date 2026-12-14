# task-service

Микросервис «Задачи» (вариант 2 ЛР6) на Go kit: сервисный слой, эндпоинты, HTTP- и gRPC-транспорт, in-memory репозиторий.

HTTP: `POST /tasks`, `GET /tasks/{id}`, `PATCH /tasks/{id}/done`. gRPC: `task.v1.TaskService` (Create, GetByID, MarkDone).
