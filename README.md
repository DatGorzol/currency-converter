# Currency Converter Microservice / Микросервис Конвертации Валют

Currency Converter built in Go using Gin framework.  
Supports currency conversion, caching of rates, and history of conversions.  

Конвертер валют, написанный на Go с использованием Gin.  
Поддерживает конвертацию валют, кэширование курсов и историю конвертаций.

---

## Features / Функции

- Convert currencies using [ExchangeRate-API](https://www.exchangerate-api.com/)  
- In-memory caching for faster conversion  
- Stores last 100 conversion records  
- Validates currency codes  
- Rounds results to 2 decimal places  

- Конвертация валют через [ExchangeRate-API](https://www.exchangerate-api.com/)  
- Кэширование курсов в памяти для ускорения конвертации  
- Хранение последних 100 конвертаций  
- Валидация кодов валют  
- Округление результатов до 2 знаков  

---

## API Endpoints / Маршруты API

| Method / Метод | Path / Путь       | Description / Описание             |
|----------------|-----------------|----------------------------------|
| GET            | /health         | Health check / Проверка сервиса   |
| GET            | /convert        | Convert currencies / Конвертация валют |
| GET            | /history        | Get conversion history / История конвертаций |
| GET            | /rates          | Get latest exchange rates / Последние курсы валют |

---

## Example Requests / Примеры запросов

**Convert 100 USD to EUR / Конвертация 100 USD в EUR:**

