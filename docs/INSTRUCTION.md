# Инструкция: от установки программ до защиты

Инструкция рассчитана на Windows 10/11 с PowerShell. Там, где на macOS или Linux команды отличаются, это указано отдельно. Все команды, кроме установки программ, одинаковы во всех системах.

## Сначала прочитайте

Файлы проекта написаны без запуска: компиляция, тесты и Docker ещё ни разу не проверялись. Поэтому первый запуск по этой инструкции и есть первая проверка. Если на каком-то шаге появилась ошибка, не исправляйте код наугад. Скопируйте команду и весь её вывод целиком и пришлите. По тексту ошибки причину можно найти и исправить точно.

Шаги идут по порядку. Переходите к следующему, только когда предыдущий прошёл без ошибок.

## 1. Что установить

Нужны четыре программы. PostgreSQL, Redis, Kafka и protoc ставить не нужно: они работают внутри Docker.

### 1.1. Go

Язык, на котором написаны все сервисы. Нужен, чтобы собирать проект, запускать тесты и считать покрытие.

Где скачать: https://go.dev/dl/

Windows:
1. Скачайте файл `go1.XX.X.windows-amd64.msi` (подойдёт версия 1.25 или новее).
2. Запустите его и нажимайте «Next» до конца. Установщик сам добавит Go в переменную PATH.
3. Закройте все окна PowerShell и откройте новое, иначе PATH не обновится.

macOS: скачайте `.pkg` (`arm64` для Mac на процессорах M1–M4, `amd64` для Mac на Intel) и установите. Или командой `brew install go`, если стоит Homebrew.

Linux: скачайте `go1.XX.X.linux-amd64.tar.gz` и выполните команды со страницы https://go.dev/doc/install (распаковка в `/usr/local/go` и строка `export PATH=$PATH:/usr/local/go/bin` в `~/.profile`).

Проверка:

```bash
go version
```

Должно появиться, например, `go version go1.25.4 windows/amd64`. Если появилось «go не является внутренней или внешней командой», PowerShell был открыт до установки: закройте его и откройте снова.

### 1.2. Git

Система контроля версий. Нужна, чтобы сохранять историю изменений и загрузить проект на GitHub.

Где скачать: https://git-scm.com/downloads

Windows: скачайте «Git for Windows» и установите. Во всех окнах можно оставить варианты по умолчанию. Важно, чтобы в окне «Adjusting your PATH environment» был выбран вариант «Git from the command line and also from 3rd-party software» (он и стоит по умолчанию).

macOS: выполните `xcode-select --install` или `brew install git`.

Linux (Ubuntu): `sudo apt install git`.

Проверка:

```bash
git --version
```

Сразу укажите имя и почту. Они будут подписью под каждым сохранением (коммитом):

```bash
git config --global user.name "Имя Фамилия"
```

```bash
git config --global user.email "почта@example.com"
```

Почту лучше указать ту же, что на GitHub.

### 1.3. Docker Desktop

Запускает контейнеры: все сервисы проекта, PostgreSQL, Redis и Kafka. Каждый контейнер работает как отдельный маленький компьютер со своей программой.

Где скачать: https://www.docker.com/products/docker-desktop/

Windows:
1. Скачайте «Docker Desktop for Windows» и запустите установщик.
2. Оставьте галочку «Use WSL 2 instead of Hyper-V».
3. После установки перезагрузите компьютер.
4. Запустите Docker Desktop из меню «Пуск» и дождитесь, пока внизу слева появится зелёная надпись «Engine running».

Если Docker пишет, что нужен WSL, откройте PowerShell от имени администратора (правый клик по значку PowerShell, «Запуск от имени администратора») и выполните `wsl --install`, затем перезагрузите компьютер. Если пишет, что выключена виртуализация, её нужно включить в BIOS (пункт обычно называется Intel VT-x, AMD-V или SVM).

macOS: скачайте версию для своего процессора (Apple Silicon или Intel), перетащите Docker в «Программы» и запустите.

Linux: установите Docker Engine и плагин Compose по инструкции https://docs.docker.com/engine/install/ и добавьте себя в группу docker: `sudo usermod -aG docker $USER` (затем выйдите из системы и войдите снова).

Проверка (Docker Desktop должен быть запущен):

```bash
docker --version
```

```bash
docker compose version
```

```bash
docker run --rm hello-world
```

Последняя команда скачивает маленький тестовый образ и печатает «Hello from Docker!». Если она сработала, Docker готов.

Kafka требует памяти. Если компьютер слабый, в Docker Desktop откройте Settings → Resources и проверьте, что Docker доступно не меньше 4 ГБ памяти (на Windows с WSL 2 этот пункт может отсутствовать, тогда память выделяется автоматически).

### 1.4. Редактор кода

Подойдёт любой из двух.

VS Code (бесплатный): https://code.visualstudio.com/ — установите, затем откройте вкладку Extensions (`Ctrl+Shift+X`), найдите расширение «Go» от Go Team at Google и установите его. При первом открытии `.go`-файла VS Code предложит установить инструменты Go: нажмите «Install All».

GoLand: https://www.jetbrains.com/go/ — платный, есть пробный период 30 дней и бесплатные лицензии для студентов по программе JetBrains для образования. Поддержка Go работает сразу после установки.

### 1.5. Терминал

Все команды выполняются в терминале, находясь в папке проекта.

Windows: PowerShell (найдите в «Пуске») или терминал прямо в VS Code (меню Terminal → New Terminal). Терминал VS Code сразу открывается в папке проекта.

macOS: программа «Терминал» или терминал VS Code.

## 2. Где разместить проект

Положите папку `driving-school` туда, где в пути нет русских букв и пробелов. Go и Docker иногда ломаются на таких путях.

Windows:

```powershell
mkdir C:\projects
```

Скопируйте папку `driving-school` в `C:\projects`, затем перейдите в неё:

```powershell
cd C:\projects\driving-school
```

macOS и Linux:

```bash
mkdir -p ~/projects
```

```bash
cd ~/projects/driving-school
```

Если проект уже лежит на GitHub, вместо копирования его можно скачать командой `git clone https://github.com/ЛОГИН/driving-school.git` из папки `C:\projects`.

Откройте папку в редакторе: в VS Code меню File → Open Folder → `C:\projects\driving-school`.

## 3. Как устроен проект

Если бы проект создавался с нуля, это были бы такие шаги. Все они уже выполнены, результат лежит в папке.

1. `mkdir driving-school` и `cd driving-school` — папка проекта.
2. `go mod init driving-school` — создаёт файл `go.mod`. В нём записано имя модуля (`driving-school`) и версия Go. Все пакеты проекта импортируются через это имя, например `driving-school/internal/user`.
3. Создание каталогов: `api` для контрактов, `cmd` для программ, `internal` для кода сервисов, `migrations` для SQL.
4. Написание `.proto`-файлов в `api/` — это контракты: какие методы есть у сервиса и какие данные они принимают и возвращают.
5. Генерация Go-кода из `.proto` (шаг 4.1 ниже).
6. `go mod tidy` — скачивание библиотек (шаг 4.2 ниже).

Что где лежит:

| Папка или файл | Что внутри |
|---|---|
| `api/user/v1/user.proto`, `car.proto`, `lesson.proto` | gRPC-контракты трёх сервисов. Строки `option (google.api.http)` задают REST-адрес метода |
| `api/google/api/` | Служебные файлы Google, нужные для `option (google.api.http)` |
| `cmd/<сервис>/main.go` | Точка входа: читает настройки, подключается к базе, запускает сервер |
| `config/config.go` | Чтение переменных окружения (адреса базы, Kafka, Redis, других сервисов) |
| `internal/user`, `internal/car`, `internal/lesson` | Код сервисов. `handler.go` принимает gRPC-запрос, `service.go` проверяет данные и содержит логику, `storage.go` выполняет SQL |
| `internal/lesson/clients.go` | gRPC-вызовы из lesson-service в user-service и car-service |
| `internal/lesson/cache.go` | Кэш расписания в Redis |
| `internal/kafka`, `internal/events` | Отправка и чтение событий Kafka, описание событий |
| `internal/gateway` | REST API и Swagger UI |
| `internal/pb` | Сгенерированный код. Появится после шага 4.1, руками не правится |
| `migrations/*.sql` | Создание схем и таблиц в PostgreSQL |
| `Dockerfile` | Как собрать каждую Go-программу в образ Docker и как сгенерировать код |
| `docker-compose.yaml` | Какие контейнеры запускать, с какими настройками и в каком порядке |
| `*_test.go` | Unit-тесты |

## 4. Первый запуск

Docker Desktop должен быть запущен. Терминал открыт в папке `driving-school`.

### 4.1. Сгенерировать gRPC-код

```bash
docker build --target generated --output . .
```

Что делает: внутри временного контейнера ставит компилятор protoc и плагины, читает файлы из `api/` и кладёт результат в папку проекта:
- `internal/pb/user/v1/user.pb.go` — Go-структуры сообщений;
- `internal/pb/user/v1/user_grpc.pb.go` — gRPC-сервер и gRPC-клиент;
- `internal/pb/user/v1/user.pb.gw.go` — перевод REST-запросов в gRPC;
- то же для `car` и `lesson`;
- `internal/gateway/api.swagger.json` — описание API для Swagger.

Первый раз команда работает несколько минут: скачивается образ Go и плагины. Последняя точка в команде означает «текущая папка», а `--output .` означает «выложить результат в текущую папку».

Проверка: в папке `internal/pb` появились три подпапки, а в `internal/gateway` появился файл `api.swagger.json`.

Повторять эту команду нужно только после изменения `.proto`-файлов.

### 4.2. Скачать зависимости

```bash
go mod tidy
```

Что делает: находит все библиотеки, которые импортирует код (gRPC, pgx, go-redis, kafka-go, testify и другие), скачивает их и записывает версии в `go.mod`, а контрольные суммы в `go.sum`.

Проверка: в `go.mod` появились строки `require`, рядом появился файл `go.sum`. Если Go пишет, что для проекта нужна более новая версия, он сам её скачает, нужен только интернет.

### 4.3. Проверить, что всё собирается

```bash
go build ./...
```

Что делает: компилирует все пакеты проекта. Если команда ничего не вывела, ошибок нет. `./...` означает «эта папка и все вложенные».

### 4.4. Запустить тесты

```bash
go test ./...
```

Что делает: запускает все unit-тесты. Тестам не нужны Docker, база и Kafka: вместо них используются заглушки. Для каждого пакета появится строка `ok` или `FAIL`. Строки `no test files` у пакетов `cmd/...` и `internal/pb/...` нормальны.

### 4.5. Запустить только PostgreSQL, Redis и Kafka

Этот шаг необязательный, но помогает убедиться, что инфраструктура работает, до запуска сервисов.

```bash
docker compose up -d postgres redis kafka
```

Что делает: скачивает образы и запускает три контейнера в фоне (`-d`). При первом запуске PostgreSQL выполняет SQL-файлы из `migrations/` и создаёт схемы и таблицы.

```bash
docker compose ps
```

Что делает: показывает контейнеры и их состояние. Подождите около минуты и повторите команду: у всех трёх в колонке STATUS должно быть `(healthy)`. Kafka становится healthy позже всех.

Проверить, что таблицы созданы:

```bash
docker compose exec postgres psql -U postgres -d driving_school -c "\dt *.*"
```

В списке должны быть `users.users`, `cars.cars` и `lessons.lessons`.

### 4.6. Запустить весь проект

```bash
docker compose up --build
```

Что делает: собирает образы четырёх Go-программ (`--build`) и запускает все семь контейнеров: postgres, redis, kafka, user-service, car-service, lesson-service, api-gateway. Логи всех контейнеров идут в этот терминал. Первая сборка занимает несколько минут.

Порядок запуска задан в `docker-compose.yaml`: сервисы ждут, пока PostgreSQL, Redis и Kafka станут healthy. В первые секунды в логе могут быть строки «Kafka ещё не готова, повторяю», это нормально.

Проект запущен, когда в логе появились строки:
- `gRPC-сервер запущен service=user-service`;
- `gRPC-сервер запущен service=car-service`;
- `gRPC-сервер запущен service=lesson-service`;
- `api-gateway запущен ... swagger=http://localhost:8080/docs/index.html`.

Оставьте этот терминал открытым. Для остальных команд откройте второй терминал в той же папке (в VS Code кнопка «+» в панели терминала).

Остановить проект: `Ctrl+C` в первом терминале, затем:

```bash
docker compose down
```

### 4.7. Открыть Swagger

В браузере откройте http://localhost:8080/docs/index.html

Откроется Swagger UI со списком методов, сгруппированных по сервисам: UserService, CarService, LessonService. Как отправить запрос:
1. Нажмите на метод, например `POST /api/v1/users`.
2. Нажмите «Try it out».
3. Впишите JSON в поле «body».
4. Нажмите «Execute».
5. Ниже в «Server response» появятся код ответа (200 — успех) и ответ.

## 5. Сценарий демонстрации

Проект запущен (шаг 4.6), Swagger открыт. ID в ответах могут отличаться, если база уже содержит данные. Чтобы начать с чистой базы: `docker compose down -v`, затем `docker compose up --build`.

Дату занятий берите в будущем, иначе они не попадут в расписание. В примерах ниже стоит 20 декабря 2026 года.

### 5.1. Создать ученика

`POST /api/v1/users`

```json
{
  "fullName": "Иван Петров",
  "email": "ivan@example.com",
  "password": "secret123",
  "role": "student",
  "phone": "+79990000001"
}
```

Ответ 200 с `"id": 1`. Пароля в ответе нет. В базе он хранится только как хеш, это видно на шаге 5.11.

### 5.2. Создать инструктора

`POST /api/v1/users`

```json
{
  "fullName": "Мария Смирнова",
  "email": "maria@example.com",
  "password": "secret123",
  "role": "instructor",
  "phone": "+79990000002"
}
```

Ответ 200 с `"id": 2`. Повторная отправка того же запроса вернёт 409: email уникален.

### 5.3. Создать автомобиль

`POST /api/v1/cars`

```json
{
  "brand": "Lada",
  "model": "Vesta",
  "registrationNumber": "А123ВС77"
}
```

Ответ 200 с `"id": 1` и `"status": "available"`.

### 5.4. Создать занятие

`POST /api/v1/lessons`

```json
{
  "studentId": 1,
  "instructorId": 2,
  "carId": 1,
  "startTime": "2026-12-20T10:00:00+03:00",
  "endTime": "2026-12-20T11:30:00+03:00"
}
```

Ответ 200 с `"status": "planned"`. Время в ответе показано в UTC: `10:00+03:00` превратится в `07:00:00Z`, это то же самое время.

Проверки, которые можно показать преподавателю (каждый запрос должен вернуть ошибку с понятным текстом):
- `"instructorId": 1` — ошибка 400: у пользователя 1 роль student, а нужна instructor;
- `"carId": 99` — ошибка 404: автомобиль не найден;
- `"endTime"` раньше `"startTime"` — ошибка 400;
- тот же запрос ещё раз — ошибка 400: у инструктора уже есть занятие в это время.

### 5.5. Показать, что сработал gRPC

Во втором терминале:

```bash
docker compose logs lesson-service user-service car-service
```

При создании занятия в логе появляются строки:
- в lesson-service: `gRPC-запрос в user-service: GetUser id=2`, `gRPC-запрос в user-service: GetUser id=1`, `gRPC-запрос в car-service: CheckCarAvailability id=1`;
- в user-service: `gRPC GetUser id=2` и `gRPC GetUser id=1`;
- в car-service: `gRPC CheckCarAvailability id=1`.

Это синхронные вызовы: lesson-service ждёт ответа и только потом сохраняет занятие. Код вызовов лежит в `internal/lesson/clients.go`, а методы описаны в `api/user/v1/user.proto` и `api/car/v1/car.proto`.

### 5.6. Показать, что событие ушло в Kafka

```bash
docker compose logs lesson-service car-service
```

Нужны строки:
- в lesson-service: `событие отправлено в Kafka topic=lesson.created`;
- в car-service: `получено событие из Kafka topic=lesson.created` и `car-service: автомобиль занят на занятии`.

Получается, что lesson-service отправил сообщение, Kafka его сохранила, а car-service прочитал. Сервисы при этом друг друга не вызывали.

Сообщения можно прочитать прямо из Kafka:

```bash
docker compose exec kafka /opt/kafka/bin/kafka-console-consumer.sh --bootstrap-server localhost:9092 --topic lesson.created --from-beginning
```

Команда печатает все сообщения топика в JSON и ждёт новых. Выход: `Ctrl+C`. Список топиков:

```bash
docker compose exec kafka /opt/kafka/bin/kafka-topics.sh --bootstrap-server localhost:9092 --list
```

### 5.7. Показать, что Redis кэширует расписание

`GET /api/v1/schedule/{user_id}`, в поле `user_id` впишите `2` (инструктор).

Первый запрос: в ответе `"fromCache": false`, в логе lesson-service строка `расписания нет в кэше (cache miss), читаю из PostgreSQL`.

Нажмите «Execute» ещё раз: `"fromCache": true`, в логе `расписание взято из кэша Redis (cache hit)`.

Что лежит в Redis:

```bash
docker compose exec redis redis-cli KEYS "schedule:*"
```

```bash
docker compose exec redis redis-cli TTL schedule:user:2
```

Первая команда покажет ключ `schedule:user:2`, вторая покажет, сколько секунд ему осталось жить (не больше 600, то есть 10 минут).

### 5.8. Отменить занятие

`POST /api/v1/lessons/{id}/cancel`, в поле `id` впишите `1`, тело:

```json
{
  "reason": "ученик заболел"
}
```

Ответ: `"status": "cancelled"`, `"cancelReason": "ученик заболел"`. В логе car-service появится `получено событие из Kafka topic=lesson.cancelled` и `car-service: бронь автомобиля снята`.

Повторите шаг 5.7: первый запрос снова вернёт `"fromCache": false`, потому что при отмене кэш удалён, и отменённого занятия в расписании уже нет.

### 5.9. Автомобиль стал недоступен (событие CarUnavailable)

1. Создайте новое занятие как в шаге 5.4, но на 12:00–13:30 того же дня. Запомните его `id` (например, 2).
2. `PATCH /api/v1/cars/{id}/status`, `id` = `1`, тело `{"status": "unavailable"}`.
3. `GET /api/v1/lessons/{id}` для занятия 2: `"status": "cancelled"`, `"cancelReason": "автомобиль недоступен"`.

В логах car-service: `событие отправлено в Kafka topic=car.unavailable`. В логах lesson-service: `получено событие из Kafka topic=car.unavailable` и `обработано событие CarUnavailable car_id=1 cancelled_lessons=1`.

Здесь Kafka работает в обратную сторону: car-service отправляет событие, lesson-service его обрабатывает. Если сразу после этого создать занятие на машину 1, придёт ошибка 400: автомобиль недоступен.

### 5.10. Записать ученика на свободное занятие и отметить проведённым

1. Верните машине статус `available` (`PATCH /api/v1/cars/1/status`, `{"status": "available"}`).
2. Создайте занятие без ученика: в теле шага 5.4 уберите `studentId` и поставьте время 14:00–15:30.
3. `POST /api/v1/lessons/{id}/enroll` с телом `{"studentId": 1}` — ученик записан.
4. `PATCH /api/v1/lessons/{id}/status` с телом `{"status": "completed"}` — занятие проведено.

### 5.11. Показать данные в PostgreSQL

```bash
docker compose exec postgres psql -U postgres -d driving_school -c "SELECT id, full_name, email, role, password_hash FROM users.users;"
```

В колонке `password_hash` строка вида `$2a$10$...`: это хеш bcrypt, по нему нельзя восстановить пароль.

```bash
docker compose exec postgres psql -U postgres -d driving_school -c "SELECT id, student_id, instructor_id, car_id, status, cancel_reason FROM lessons.lessons;"
```

### 5.12. Показать тесты и покрытие

Раздел 6 ниже.

## 6. Тесты и покрытие

Запуск всех тестов:

```bash
go test ./...
```

Подробный вывод с названием каждого теста:

```bash
go test -v ./internal/lesson/
```

Подсчёт покрытия. Считается наш код, без сгенерированного `internal/pb` и без `cmd`, где только запуск программ:

```bash
go test ./... "-coverpkg=./config/...,./internal/app/...,./internal/kafka/...,./internal/user/...,./internal/car/...,./internal/lesson/...,./internal/gateway/..." "-coverprofile=coverage.out"
```

```bash
go tool cover "-func=coverage.out"
```

Последняя строка, например `total: (statements) 63.2%`, и есть итоговое покрытие. Кавычки нужны для PowerShell: без них он разбивает аргументы с точками и запятыми.

Отчёт в браузере, где покрытые строки зелёные, а непокрытые красные:

```bash
go tool cover "-html=coverage.out" -o coverage.html
```

Затем откройте файл `coverage.html` двойным щелчком.

Не покрыты тестами файлы `storage.go`: они выполняют SQL и работают только с настоящим PostgreSQL. Их проверяет демонстрация из раздела 5. Если итог окажется меньше 50%, пришлите вывод `go tool cover "-func=coverage.out"`, тогда добавятся тесты для непокрытых функций.

Впишите полученный процент в раздел «Покрытие» в `README.md`.

Что проверяют тесты:

| Требование | Где тест |
|---|---|
| Создание пользователя, хеш пароля, проверка данных | `internal/user/service_test.go` |
| Проверка пользователя (роль, существование) | `internal/lesson/service_test.go`, `TestCreateLessonValidation` |
| Создание занятия | `internal/lesson/service_test.go`, `TestCreateLessonSuccess` |
| Доступность автомобиля | `internal/car/service_test.go`, `TestCheckAvailability`; `internal/lesson/service_test.go` |
| Пересечение занятий | `TestOverlaps`, `TestCreateLessonInstructorOverlap`, `TestCreateLessonCarOverlap` |
| Отмена занятия | `TestCancelLesson`, `TestHandleCarUnavailableCancelsFutureLessons` |
| Работа с кэшем | `internal/lesson/cache_test.go`, `TestScheduleUsesCacheOnSecondRequest` |
| Отправка и чтение Kafka | `internal/kafka/kafka_test.go` |
| gRPC-обработчики и коды ошибок | `handler_test.go` в каждом сервисе |
| REST и Swagger | `internal/gateway/gateway_test.go` |

## 7. Загрузка на GitHub

Перед загрузкой выполните шаги 4.1 и 4.2: тогда в репозиторий попадут сгенерированный код и `go.sum`, и проект соберётся у преподавателя без дополнительных шагов.

### 7.1. Создать репозиторий

1. Зарегистрируйтесь или войдите на https://github.com
2. Справа вверху «+» → «New repository».
3. Repository name: `driving-school`.
4. Выберите Public или Private (если Private, потом добавьте преподавателя в Settings → Collaborators).
5. Галочки «Add a README», «.gitignore» и «license» не ставьте: эти файлы уже есть в проекте.
6. «Create repository». Откроется страница с адресом вида `https://github.com/ЛОГИН/driving-school.git`.

### 7.2. Первый коммит

В терминале в папке проекта:

```bash
git init
```

Создаёт пустой репозиторий (скрытую папку `.git`).

```bash
git add .
```

Добавляет все файлы в будущий коммит. Файлы из `.gitignore` (`.env`, `coverage.out`, настройки IDE) не добавляются.

```bash
git status
```

Показывает, что будет сохранено. Проверьте, что в списке нет файла `.env`.

```bash
git commit -m "Учебный проект: система учёта занятий автошколы"
```

Сохраняет снимок файлов с подписью.

### 7.3. Отправить на GitHub

```bash
git branch -M main
```

Называет основную ветку `main`, как ждёт GitHub.

```bash
git remote add origin https://github.com/ЛОГИН/driving-school.git
```

Связывает папку с репозиторием на GitHub (подставьте свой адрес).

```bash
git push -u origin main
```

Отправляет коммиты на GitHub. На Windows откроется окно входа в GitHub через браузер. На macOS и Linux Git спросит логин и пароль: вместо пароля нужен токен, его создают на GitHub в Settings → Developer settings → Personal access tokens.

### 7.4. Проверить

Обновите страницу репозитория на GitHub. Должны быть видны папки `api`, `cmd`, `config`, `docs`, `internal`, `migrations` и файлы `README.md`, `Dockerfile`, `docker-compose.yaml`, `go.mod`, `go.sum`. Файла `.env` быть не должно. README показывается под списком файлов.

Следующие изменения отправляются тремя командами: `git add .`, `git commit -m "что изменено"`, `git push`.

## 8. Возможные ошибки

| Что видно | Причина и что делать |
|---|---|
| `error during connect` или `Cannot connect to the Docker daemon` | Docker Desktop не запущен. Запустите его и дождитесь «Engine running» |
| `WSL 2 installation is incomplete` или ошибка про виртуализацию | Выполните `wsl --update` в PowerShell от имени администратора и перезагрузите компьютер. Проверьте, что виртуализация включена в BIOS |
| При скачивании образов `403 Forbidden`, `TLS handshake timeout` или долгое ожидание | Нет доступа к Docker Hub. В Docker Desktop откройте Settings → Docker Engine, добавьте в JSON строку `"registry-mirrors": ["https://mirror.gcr.io"]`, нажмите «Apply & restart» |
| `go: ... dial tcp ... timeout` при `go mod tidy` | Нет доступа к proxy.golang.org. Попробуйте другую сеть или выполните `go env -w GOPROXY=https://goproxy.io,direct` |
| `pattern api.swagger.json: no matching files found` или `package driving-school/internal/pb/... is not in std` | Не выполнена генерация кода. Выполните шаг 4.1 |
| `missing go.sum entry` | Не выполнен `go mod tidy`. Выполните шаг 4.2 |
| `go.mod requires go >= 1.25` | Установлена старая версия Go. Поставьте новую или проверьте, что есть интернет: Go скачает нужную версию сам |
| `Bind for 0.0.0.0:8080 failed: port is already allocated` | Порт 8080 занят другой программой. Создайте файл `.env` со строкой `GATEWAY_PORT=8081` и откройте Swagger на http://localhost:8081/docs/index.html |
| `relation "users.users" does not exist` | Миграции не выполнились, потому что база уже существовала. Выполните `docker compose down -v` и запустите проект снова |
| Сервис перезапускается, в логе `Kafka ещё не готова` | В первую минуту это нормально. Если продолжается дольше трёх минут, пришлите вывод `docker compose logs kafka` |
| В Swagger ответ `503` или `Unavailable` | Сервис ещё не запустился или упал. Посмотрите `docker compose ps` и логи этого сервиса |
| `make: command not found` на Windows | `make` на Windows не установлен, это нормально. Используйте команды из этой инструкции |

Если ошибки нет в таблице, пришлите команду и весь её вывод.

## 9. Полезные команды

| Команда | Что делает |
|---|---|
| `docker compose ps` | Какие контейнеры запущены и в каком они состоянии |
| `docker compose logs lesson-service` | Логи одного сервиса |
| `docker compose logs -f lesson-service` | Логи в реальном времени (выход `Ctrl+C`) |
| `docker compose restart lesson-service` | Перезапустить один сервис |
| `docker compose down` | Остановить всё, данные базы сохраняются |
| `docker compose down -v` | Остановить всё и удалить данные базы |
| `docker compose up --build` | Пересобрать и запустить после изменения кода |

## 10. Stepik

Курс на Stepik проходится отдельно. Если преподаватель попросит подтверждение, приложите сертификат или скриншот страницы с пройденным курсом.
