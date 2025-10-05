# 🔗 ShortLink Service

![Go](https://img.shields.io/badge/Go-1.25%2B-blue)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-Database-blue)
![Chi](https://img.shields.io/badge/Chi-Router-lightgrey)
![Docker](https://img.shields.io/badge/Docker-Ready-blue)
![License](https://img.shields.io/badge/License-MIT-yellow)

Высокопроизводительный микросервис для сокращения URL-ссылок, построенный на чистой архитектуре с использованием Go и PostgreSQL.

## ✨ Особенности

*   **Создание коротких ссылок**: Преобразование длинных URL в компактные хеши
*   **Автоматическое перенаправление**: HTTP 302 редирект при переходе по короткой ссылке
*   **Уникальные хеши**: Автоматическое разрешение коллизий хешей
*   **Статистика переходов**: Подсчет количества кликов по каждой ссылке
*   **RESTful API**: Простой и понятный JSON API
*   **Чистая архитектура**: Следование принципам Clean Architecture
*   **Graceful shutdown**: Корректное завершение работы сервера
*   **CORS поддержка**: Готова к использованию в веб-приложениях
*   **Docker контейнеризация**: Полная готовность к развертыванию

## 🏗 Архитектура

Проект построен по принципам чистой архитектуры

## 🛠 Технологии

*   **Go 1.25+** - основной язык программирования
*   **PostgreSQL** - основная база данных
*   **Chi** - высокопроизводительный HTTP роутер
*   **pgx** - драйвер PostgreSQL для Go
*   **Squirrel** - SQL builder
*   **Docker & Docker Compose** - контейнеризация

## API 

* Request
```bash 
POST /shortlink
Content-Type: application/json

{
  "url": "https://example.com/very/long/url/that/you/want/to/shorten"
}
```

* Response

```bash
{
  "short_url": "http://localhost:8080/abc123def45"
}
```


------------------------------------------------


* Request
```bash
GET /http://localhost:8080/abc123def45
```

* Response 
```bash
HTTP 302 Redirect на оригинальный URL
```

