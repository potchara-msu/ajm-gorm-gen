# ajm-gorm-gen

## ภาษาไทย

`ajm-gorm-gen` เป็นเครื่องมือบรรทัดคำสั่งที่อ่าน schema ของ PostgreSQL หรือ MySQL (รวม MariaDB) แล้วสร้างโค้ด GORM: struct ของ entity (ชื่อเอกพจน์), field ของ relation และ query struct แบบ type-safe เครื่องมือเรียก [gorm.io/gen](https://github.com/go-gorm/gen) เป็นไลบรารีในโปรเซสเดียวกัน ไม่ได้สั่งงานผ่าน shell

### ลำดับการทำงาน

1. เชื่อมต่อ PostgreSQL หรือ MySQL แล้วอ่านตาราง คอลัมน์ primary key, unique constraint และ foreign key จาก `information_schema` อ่านเฉพาะ base table ไม่รวม view
2. สร้างกราฟความสัมพันธ์ในหน่วยความจำ (ตารางเป็น node, foreign key เป็น edge) แล้วสรุป relation จากกราฟ
3. เรียก gorm.io/gen สร้าง entity, relation field และ query struct

การอ่าน schema มีกำหนดเวลา 60 วินาที สำหรับ PostgreSQL เครื่องมือตั้ง `search_path` ของการเชื่อมต่อให้ตรงกับ `--schema` สำหรับ MySQL ใช้อ่านฐานข้อมูลที่ระบุใน DSN (`DATABASE()`)

### ติดตั้ง

โปรเจกต์นี้ใช้ Go 1.26

```bash
go install github.com/potchara-msu/ajm-gorm-gen@latest
```

แท็กรุ่นล่าสุดคือ `v0.1.0` คำสั่ง `@latest` ติดตั้งแท็ก semver ที่สูงสุด ถ้าต้องการ commit ล่าสุดบน `master` ให้ใช้ `@master`

```bash
go install github.com/potchara-msu/ajm-gorm-gen@v0.1.0
```

รันครั้งเดียวโดยไม่ติดตั้ง

```bash
go run github.com/potchara-msu/ajm-gorm-gen@latest -d "postgres://user@localhost:5432/mydb?sslmode=disable" -o ./model
```

MySQL / MariaDB ใช้ `--driver mysql` หรือให้เครื่องมือเดาจากรูปแบบ DSN ดู [MySQL / MariaDB](#th-mysql)

### วิธีใช้

ต้องรันจากโปรเจกต์ที่มี `go.mod` อยู่แล้ว เพราะ gorm gen ใช้ `go.mod` หา import path ของ package entity ที่โค้ด query ต้องอ้างถึง

```bash
ajm-gorm-gen -d "postgres://user@localhost:5432/mydb?sslmode=disable" -o ./model
```

อย่าใส่รหัสผ่านในบรรทัดคำสั่ง (จะค้างในประวัติของ shell และโผล่ใน `ps`) ส่ง DSN ผ่านตัวแปรแวดล้อม `SCHEMA_GEN_DSN` สำหรับ PostgreSQL ใส่รหัสผ่านใน `PGPASSWORD` ได้ ไดรเวอร์ MySQL ไม่ได้อ่าน `PGPASSWORD` รหัสผ่านต้องอยู่ใน DSN

```bash
export PGPASSWORD='...'
export SCHEMA_GEN_DSN="host=localhost user=app dbname=mydb sslmode=disable"
ajm-gorm-gen -o ./model
```

ถ้าเชื่อมต่อไม่สำเร็จและข้อความ error มี DSN ติดมา เครื่องมือจะแทนที่ด้วย `<dsn>` เพื่อไม่ให้รหัสผ่านหลุดออกมา

`-o` คือโฟลเดอร์รากของโมเดล ค่าเริ่มต้นคือ `./model` เครื่องมือจะสร้าง `<out>/entity`, `<out>/query` และ `<out>/script/main.go` ค่าเริ่มต้นของ `--model-pkg` คือ `entity` จึงได้ `./model/entity`

<a id="th-flags"></a>

### ตัวเลือก

| ตัวเลือก | ค่าเริ่มต้น | ความหมาย |
| --- | --- | --- |
| `-d`, `--dsn` | `$SCHEMA_GEN_DSN` | DSN ของ PostgreSQL (`postgres://...` หรือ `key=value`) หรือของ MySQL (`user:pass@tcp(host:3306)/db?...`) |
| `--driver` | เดาจาก DSN | `postgres` หรือ `mysql` ถ้าไม่ระบุจะดูจากรูปแบบ DSN และถ้าเดาไม่ได้จะใช้ `postgres` ค่าที่ระบุเองชนะการเดาเสมอ |
| `-o`, `--out` | `./model` | โฟลเดอร์รากของโมเดล สร้าง `<out>/entity`, `<out>/query` และ `<out>/script/main.go` |
| `--model-pkg` | `entity` | ชื่อโฟลเดอร์ย่อยของ entity ภายใต้ `--out` ต้องเป็นชื่อโฟลเดอร์ชั้นเดียว และห้ามใช้ `query` หรือ `script` |
| `--schema` | `public` | schema ของ PostgreSQL ที่จะอ่าน MySQL ไม่ใช้ค่านี้ ระบบอ่านฐานข้อมูลใน DSN |
| `-t`, `--tables` | ทุกตาราง | เลือกเฉพาะบางตาราง คั่นด้วย comma |
| `--without-context` | `false` | สร้าง query API แบบไม่ต้องส่ง context (โหมด `gen.WithoutContext`) |
| `--no-nullable-pointers` | `false` | ไม่แปลงคอลัมน์ที่เป็น NULL ได้ให้เป็น pointer |
| `--with-join-models` | `false` | สร้าง entity ให้ join table ล้วนด้วย |
| `--dry-run` | `false` | พิมพ์กราฟและ relation ที่อนุมานได้ แล้วจบ โดยไม่เขียนไฟล์ |
| `--no-script` | `false` | ไม่เขียนสคริปต์ gorm-gen ที่ `<out>/script/main.go` |

`--driver` รับชื่ออื่นที่หมายถึงเอนจินเดียวกันด้วย: `postgresql`, `pg`, `pgx` คือ PostgreSQL และ `mariadb` คือ MySQL

การเดาจาก DSN

- `postgres://` หรือ `postgresql://` เป็น PostgreSQL
- `host=`, `dbname=`, `sslmode=`, `user=` หรือ `port=` แบบ key=value ของ libpq เป็น PostgreSQL
- `mysql://`, `mariadb://`, `user:pass@tcp(host)/db`, `user@unix(/path)/db` และ `user:pass@/db` เป็น MySQL
- รูปแบบ `mysql://` และ `mariadb://` ถูกแปลงเป็น DSN ของ [go-sql-driver/mysql](https://github.com/go-sql-driver/mysql) ให้ ถ้าไม่ระบุพอร์ตจะใช้ `3306`

### ไฟล์ที่ได้

```text
model/                  # -o ./model
  entity/               # struct ของตาราง ชื่อเอกพจน์ และ TableName() ชี้ไปที่ชื่อตารางจริง
    department.gen.go
    employee.gen.go
    user_role.gen.go
  query/                # query struct แบบ type-safe
    gen.go              # query.Use(db), query.SetDefault(db), query.Department, ...
    department.gen.go
    employee.gen.go
  script/
    main.go             # โปรแกรม gorm.io/gen ที่สร้างชุดเดียวกัน เก็บลง git ได้
```

ชื่อ struct ถูกกำหนดตั้งแต่ตอนสร้างผ่าน `GenerateModelAs` จึงไม่มีการเปลี่ยนชื่อทีหลัง query struct ใช้ชื่อเดียวกับ entity ชื่อไฟล์เป็น snake_case ของชื่อ struct เอกพจน์

| ตาราง | struct | ไฟล์ |
| --- | --- | --- |
| `departments` | `Department` | `department.gen.go` |
| `user_roles` | `UserRole` | `user_role.gen.go` |
| `people` | `Person` | `person.gen.go` |

คอลัมน์ที่เป็น NULL ได้จะเป็น pointer เว้นแต่ใส่ `--no-nullable-pointers` คอลัมน์จำนวนเต็มแบบ unsigned ของ MySQL จะเป็นชนิด `uint` ที่สอดคล้องกัน field ที่สร้างมี GORM tag ของ index และชนิดข้อมูล คอลัมน์ `deleted_at` ที่เป็นเวลาจะเป็น `gorm.DeletedAt`

ถ้ายังส่ง `-o` ที่ลงท้ายด้วยโฟลเดอร์ชื่อ `query` (เช่น `-o ./model/query`) เครื่องมือจะเตือนแล้วใช้โฟลเดอร์แม่เป็นราก จะไม่สร้าง `query/query` ซ้อนกัน ให้ใช้ `-o ./model`

ตัวอย่างการเรียกใช้ (ค่าเริ่มต้นสร้าง API ที่รับ context)

```go
q := query.Use(db)
dep, err := q.Department.WithContext(ctx).Preload(q.Department.Employees).First()
emp, err := q.Employee.WithContext(ctx).
    Preload(q.Employee.Projects).
    Preload(q.Employee.Manager).
    First()
```

<a id="th-mysql"></a>

### MySQL / MariaDB

ใช้ `--driver mysql` และ DSN ของ go-sql-driver/mysql ซึ่งต้องมีชื่อฐานข้อมูลท้าย DSN

```text
user:pass@tcp(127.0.0.1:3306)/db?charset=utf8mb4&parseTime=True&loc=Local
```

เก็บ DSN ไว้ในตัวแปรแวดล้อม อย่าใส่รหัสผ่านในบรรทัดคำสั่ง

```bash
read -rs DB_PASS
export SCHEMA_GEN_DSN="app:${DB_PASS}@tcp(127.0.0.1:3306)/mydb?charset=utf8mb4&parseTime=True&loc=Local"

ajm-gorm-gen --driver mysql -o ./model
```

DSN แบบ `user:pass@tcp(...)/db` ถูกเดาเป็น MySQL อยู่แล้ว จึงไม่จำเป็นต้องใส่ `--driver` ก็ได้

สิ่งที่ต่างจาก PostgreSQL

- อ่าน `information_schema` ของฐานข้อมูลปัจจุบัน (`DATABASE()`) ได้แก่ตาราง คอลัมน์ primary key, unique constraint และ foreign key (`KEY_COLUMN_USAGE` ร่วมกับ `REFERENTIAL_CONSTRAINTS`) ใน MySQL unique index ทุกตัวเป็น constraint จึงใช้ตัดสิน HasOne ได้
- `COLUMN_DEFAULT` ที่เป็น NULL อ่านผ่าน `sql.NullString` จึงไม่ทำให้การสแกนล้ม
- `--schema` ไม่มีผล ถ้าส่งค่าอื่นที่ไม่ใช่ `public` เครื่องมือจะพิมพ์ว่าข้ามค่านั้น แล้วใช้ฐานข้อมูลใน DSN
- สคริปต์ที่สร้างให้ import `gorm.io/driver/mysql` และบันทึกเอนจินไว้ในไฟล์ (`const driverName = "mysql"` และบรรทัด `Driver: mysql` ในคอมเมนต์) รันซ้ำด้วย `SCHEMA_GEN_DSN="..." go run ./model/script`
- บน Linux ที่ `lower_case_table_names=0` ชื่อตารางแยกตัวพิมพ์เล็กใหญ่ ใช้ชื่อให้ตรงกับที่สร้างไว้
- gorm.io/gen แปลง `JSON` และ `ENUM` เป็น `string` (คอลัมน์ที่เป็น NULL ได้จึงเป็น `*string`), `TINYINT(1)` เป็น `bool` และคอลัมน์จำนวนเต็มแบบ `UNSIGNED` เป็น `uint32` / `uint64` ถ้าต้องการชนิดอื่นให้แก้ในสคริปต์ด้วย `gen.FieldType`

โปรเจกต์ที่นำโค้ดที่สร้างออกไปใช้กับ MySQL ต้องมี `gorm.io/driver/mysql` ใน `go.mod` (`go get gorm.io/driver/mysql`)

### สคริปต์ gorm-gen

ทุกครั้งที่รัน ถ้าไม่ได้ใส่ `--no-script` เครื่องมือจะเขียนโปรแกรม Go ที่ `./model/script/main.go` โปรแกรมนี้เรียก `gorm.io/gen` โดยตรงด้วย `GenerateModelAs` และ `FieldRelate` ของทุกตารางและทุก relation ที่อนุมานได้ คอมเมนต์หัวไฟล์เป็นภาษาไทย

เก็บไฟล์นี้ลง git ได้ เพื่อให้เห็นที่มาของแต่ละ relation แก้ relation ในสคริปต์ได้ (เพิ่ม ลบ หรือปรับ tag) โดยไม่ต้องรัน `ajm-gorm-gen` ใหม่ แล้วสร้าง entity กับ query ซ้ำด้วย

```bash
SCHEMA_GEN_DSN="host=localhost user=app dbname=mydb sslmode=disable" go run ./model/script
```

สคริปต์อ่าน DSN จาก `SCHEMA_GEN_DSN` ก่อน ถ้าไม่มีจึงอ่าน `DATABASE_URL` ตัว CLI เองอ่านเฉพาะ `-d` / `--dsn` และ `SCHEMA_GEN_DSN` ไม่ได้อ่าน `DATABASE_URL`

ต้องรันจาก root ของโปรเจกต์ (โฟลเดอร์ที่มี `go.mod`) เพราะ path ในสคริปต์เป็นแบบ relative เช่น `model/query` และ `model/entity`

สคริปต์เป็น `package main` อยู่ใน `model/script/` ข้างๆ `entity/` และ `query/` จึงไม่ปนกับ package `query` และไม่ทำให้ `go build ./...` พัง อย่าเขียน DSN หรือรหัสผ่านลงในไฟล์นี้

### การอนุมาน relation

| เงื่อนไข | ผลลัพธ์ |
| --- | --- |
| FK `employees.department_id -> departments.id` | `Employee.Department` เป็น BelongsTo แบบ pointer และ `Department.Employees` เป็น HasMany |
| คอลัมน์ฝั่งต้นทางเป็น primary key หรือ unique (เช่น `profiles.employee_id` เป็น primary key) | ฝั่งปลายทางเป็น HasOne แบบ pointer (`Employee.Profile`) แทน HasMany |
| join table ล้วน: มี 2 คอลัมน์พอดี แต่ละคอลัมน์เป็น FK คอลัมน์เดียว (ชี้ไปตารางเดียวกันหรือคนละตารางก็ได้) และ primary key ถ้ามีก็คือสองคอลัมน์นั้น | Many2Many ทั้งสองฝั่ง (`Employee.Projects`, `Project.Employees`) และไม่สร้าง entity ของ join table เว้นแต่ใช้ `--with-join-models` |
| FK หลายคอลัมน์ | BelongsTo / HasMany / HasOne ใช้ได้ tag เป็น `foreignKey:a,b;references:x,y` |

การตั้งชื่อ field

- BelongsTo ตัด `_id` ท้ายชื่อคอลัมน์ เช่น `manager_id` เป็น `Manager` และ `author_id` เป็น `Author` ถ้าไม่มี `_id` หรือเป็น FK หลายคอลัมน์ จะใช้ชื่อ struct ปลายทาง
- HasMany เป็นพหูพจน์ของ struct ต้นทาง เช่น `Employees` ถ้ามี FK มากกว่าหนึ่งเส้นจากตารางเดียวกันไปยังตารางเดียวกัน หรือเป็น self reference จะต่อท้าย `By` กับชื่อคอลัมน์ เช่น `PostsByAuthor`, `PostsByEditor`, `EmployeesByManager` FK หลายคอลัมน์ในกรณีนี้ใช้ชื่อ constraint แทนชื่อคอลัมน์
- HasOne ใช้ชื่อ struct ต้นทาง (เอกพจน์) และใช้ suffix `By...` ด้วยกฎเดียวกัน
- ถ้าชื่อชนกับคอลัมน์หรือ relation อื่นใน struct เดียวกัน จะต่อท้าย `Rel` เช่น `OwnerRel` ถ้ายังชนจะเป็น `Rel2`, `Rel3` ต่อไป
- ตารางและ FK ที่อ้างอิงเป็นวง (self reference หรือ FK ชี้ไปมา) ใช้ได้ เพราะสร้าง struct พื้นฐานของทุกตารางก่อน แล้วค่อยใส่ relation ในรอบที่สอง

ต้องมี foreign key constraint จริง คอลัมน์ชื่อ `user_id` อย่างเดียวไม่ทำให้เกิด relation

### ข้อจำกัด

- รองรับ PostgreSQL และ MySQL / MariaDB เท่านั้น ยังไม่รองรับ SQLite และ SQL Server
- MySQL อ่านได้ครั้งละหนึ่งฐานข้อมูล foreign key ข้าม database ถูกข้าม
- ใน PostgreSQL อ่านเฉพาะ constraint ใน `information_schema` unique index ที่สร้างด้วย `CREATE UNIQUE INDEX` โดยไม่ใช่ constraint จะไม่ถูกนับ FK นั้นจึงเป็น HasMany แทน HasOne ใน MySQL unique index เป็น constraint อยู่แล้ว จึงไม่มีช่องนี้
- Many2Many รองรับเฉพาะ join table ล้วนที่ FK เป็นคอลัมน์เดียว ตารางที่มีคอลัมน์เพิ่ม เช่น `created_at` หรือ `role` จะถูกถือเป็นตารางปกติ ได้ HasMany และ BelongsTo สองฝั่ง
- relation ซ้อน เช่น `Employee.Department.Manager` ฝั่ง query ไม่ถูกสร้าง เพราะ relation ชี้ไปที่ struct พื้นฐาน ใช้ `Preload` ซ้อนผ่านชื่อ field ของ GORM แทน
- foreign key ข้าม schema (PostgreSQL) หรือข้าม database (MySQL) ถูกข้าม และพิมพ์เป็นบรรทัด `skipped:` ตอนรัน FK ที่ชี้ไปตารางที่ไม่ได้เลือกด้วย `--tables` ก็ถูกข้ามเช่นกัน
- ชื่อตารางสองชื่อที่กลายเป็น struct เดียวกัน เช่น `user` กับ `users` ทำให้หยุดพร้อม error
- view ไม่ถูกสร้างเป็น entity
- ไฟล์ที่ gorm.io/gen v0.3.29 สร้างมีหัวข้อ `Code generated by gorm.io/gen. DO NOT EDIT.` ซ้ำสามบรรทัด เป็นพฤติกรรมของตัวสร้างเอง ไม่ทำให้ build พัง
- `go.mod` ของโปรเจกต์ที่ใช้โค้ดที่สร้างออกมาต้องมี `gorm.io/gen` และ `gorm.io/plugin/dbresolver` ถ้า build ด้วย Go รุ่นใหม่แล้วเจอ error ใน `golang.org/x/tools` หรือ `gorm.Stmt` ให้รัน `go get golang.org/x/tools@latest gorm.io/plugin/dbresolver@latest`

### ลองกับ schema ตัวอย่าง

PostgreSQL (`testdata/demo.sql` มี departments, people, employees พร้อม self reference, employee_profiles ที่ unique FK เป็น HasOne, posts ที่มี FK สองเส้นไปยัง people, และ join table `employee_projects`)

```bash
createdb schemagen_demo
psql -d schemagen_demo -f testdata/demo.sql
go run . -d "host=localhost dbname=schemagen_demo sslmode=disable" -o ./model --dry-run
```

MySQL (`testdata/demo_mysql.sql` มี departments, users, authentication ที่ unique FK เป็น HasOne, sessions, roles และ join table `user_roles` view `active_users` ไม่ถูกสร้างเป็น entity)

```bash
mysql -u root -p -e 'CREATE DATABASE schemagen_demo CHARACTER SET utf8mb4'
mysql -u root -p schemagen_demo < testdata/demo_mysql.sql
export SCHEMA_GEN_DSN="root:${DB_PASS}@tcp(127.0.0.1:3306)/schemagen_demo?charset=utf8mb4&parseTime=True&loc=Local"
go run . --driver mysql -o ./model --dry-run
```

### สัญญาอนุญาต

MIT ดูที่ [LICENSE](LICENSE)

---

## English

`ajm-gorm-gen` is a command-line tool that reads a PostgreSQL or MySQL (including MariaDB) schema and generates GORM code: singular entity structs, relation fields, and type-safe query structs. It calls [gorm.io/gen](https://github.com/go-gorm/gen) as a library in-process. It does not shell out.

### What it does

1. Connect to PostgreSQL or MySQL and read tables, columns, primary keys, unique constraints, and foreign keys from `information_schema`. Only base tables are read. Views are skipped.
2. Build an in-memory relation graph (a table is a node, a foreign key is an edge) and derive relations from that graph.
3. Call gorm.io/gen to emit entities, relation fields, and query structs.

Schema inspection times out after 60 seconds. On PostgreSQL the tool sets the connection `search_path` to `--schema`. On MySQL it reads the database named in the DSN (`DATABASE()`).

### Install

This module requires Go 1.26.

```bash
go install github.com/potchara-msu/ajm-gorm-gen@latest
```

The latest release tag is `v0.1.0`. `@latest` installs the highest semver tag. Use `@master` to build the latest commit on `master`.

```bash
go install github.com/potchara-msu/ajm-gorm-gen@v0.1.0
```

Run it once without installing:

```bash
go run github.com/potchara-msu/ajm-gorm-gen@latest -d "postgres://user@localhost:5432/mydb?sslmode=disable" -o ./model
```

For MySQL / MariaDB, pass `--driver mysql` or let the tool detect the driver from the DSN. See [MySQL / MariaDB](#en-mysql).

### Usage

Run it from a module that already has a `go.mod`. gorm gen uses that file to find the import path of the entity package that the generated query code imports.

```bash
ajm-gorm-gen -d "postgres://user@localhost:5432/mydb?sslmode=disable" -o ./model
```

Do not put a password on the command line. It stays in shell history and shows up in `ps`. Pass the DSN through `SCHEMA_GEN_DSN`. On PostgreSQL the password can live in `PGPASSWORD`. The MySQL driver does not read `PGPASSWORD`; the password has to be inside the DSN.

```bash
export PGPASSWORD='...'
export SCHEMA_GEN_DSN="host=localhost user=app dbname=mydb sslmode=disable"
ajm-gorm-gen -o ./model
```

If the connection fails and the error text contains the DSN, the tool replaces it with `<dsn>` so the password is not printed.

`-o` is the model root. The default is `./model`. The tool writes `<out>/entity`, `<out>/query`, and `<out>/script/main.go`. `--model-pkg` defaults to `entity`, which produces `./model/entity`.

<a id="en-flags"></a>

### Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `-d`, `--dsn` | `$SCHEMA_GEN_DSN` | PostgreSQL DSN (`postgres://...` or `key=value`) or MySQL DSN (`user:pass@tcp(host:3306)/db?...`) |
| `--driver` | detected from the DSN | `postgres` or `mysql`. When omitted, the DSN shape is used; if that is ambiguous, the driver is `postgres`. An explicit value always wins. |
| `-o`, `--out` | `./model` | Model root. Writes `<out>/entity`, `<out>/query`, and `<out>/script/main.go`. |
| `--model-pkg` | `entity` | Entity subfolder under `--out`. Must be a single folder name, and cannot be `query` or `script`. |
| `--schema` | `public` | PostgreSQL schema to read. Ignored for MySQL; the database in the DSN is used. |
| `-t`, `--tables` | all tables | Restrict to these tables, comma-separated. |
| `--without-context` | `false` | Generate the query API without a context parameter (`gen.WithoutContext`). |
| `--no-nullable-pointers` | `false` | Do not turn NULL-able columns into pointers. |
| `--with-join-models` | `false` | Also generate entities for pure join tables. |
| `--dry-run` | `false` | Print the inferred graph and relations, then exit without writing files. |
| `--no-script` | `false` | Do not write the gorm-gen program at `<out>/script/main.go`. |

`--driver` also accepts aliases: `postgresql`, `pg`, and `pgx` mean PostgreSQL; `mariadb` means MySQL.

DSN detection

- `postgres://` or `postgresql://` is PostgreSQL.
- A libpq key=value DSN containing `host=`, `dbname=`, `sslmode=`, `user=`, or `port=` is PostgreSQL.
- `mysql://`, `mariadb://`, `user:pass@tcp(host)/db`, `user@unix(/path)/db`, and `user:pass@/db` are MySQL.
- `mysql://` and `mariadb://` URLs are rewritten into the [go-sql-driver/mysql](https://github.com/go-sql-driver/mysql) DSN form. A missing port becomes `3306`.

### Generated files

```text
model/                  # -o ./model
  entity/               # singular structs; TableName() returns the real table name
    department.gen.go
    employee.gen.go
    user_role.gen.go
  query/                # type-safe query structs
    gen.go              # query.Use(db), query.SetDefault(db), query.Department, ...
    department.gen.go
    employee.gen.go
  script/
    main.go             # a gorm.io/gen program that reproduces the same output; safe to commit
```

Struct names are fixed up front with `GenerateModelAs`, so nothing is renamed afterwards. Query structs use the same names as the entities. File names are the snake_case form of the singular struct name.

| Table | Struct | File |
| --- | --- | --- |
| `departments` | `Department` | `department.gen.go` |
| `user_roles` | `UserRole` | `user_role.gen.go` |
| `people` | `Person` | `person.gen.go` |

NULL-able columns become pointers unless `--no-nullable-pointers` is set. MySQL unsigned integers become the matching `uint` type. Generated fields carry GORM index and type tags. A time column named `deleted_at` becomes `gorm.DeletedAt`.

If `-o` ends in a folder named `query` (for example `-o ./model/query`), the tool warns and uses the parent directory as the model root. It does not nest `query/query`. Pass `-o ./model` to avoid the warning.

Example call (the default API takes a context):

```go
q := query.Use(db)
dep, err := q.Department.WithContext(ctx).Preload(q.Department.Employees).First()
emp, err := q.Employee.WithContext(ctx).
    Preload(q.Employee.Projects).
    Preload(q.Employee.Manager).
    First()
```

<a id="en-mysql"></a>

### MySQL / MariaDB

Pass `--driver mysql` and a go-sql-driver/mysql DSN. The database name at the end of the DSN is required.

```text
user:pass@tcp(127.0.0.1:3306)/db?charset=utf8mb4&parseTime=True&loc=Local
```

Keep the DSN in the environment. Do not put the password on the command line.

```bash
read -rs DB_PASS
export SCHEMA_GEN_DSN="app:${DB_PASS}@tcp(127.0.0.1:3306)/mydb?charset=utf8mb4&parseTime=True&loc=Local"

ajm-gorm-gen --driver mysql -o ./model
```

A `user:pass@tcp(...)/db` DSN is already detected as MySQL, so `--driver` is optional for that shape.

Differences from PostgreSQL

- The tool reads `information_schema` for the current database (`DATABASE()`): tables, columns, primary keys, unique constraints, and foreign keys (`KEY_COLUMN_USAGE` joined with `REFERENTIAL_CONSTRAINTS`). In MySQL every unique index is already a constraint, so it counts toward HasOne.
- A NULL `COLUMN_DEFAULT` is scanned with `sql.NullString`, so it does not fail the read.
- `--schema` has no effect. If you pass anything other than `public`, the tool prints a note that the flag is ignored and uses the database in the DSN.
- The generated script imports `gorm.io/driver/mysql` and records the engine in the file (`const driverName = "mysql"` and a `Driver: mysql` comment line). Regenerate with `SCHEMA_GEN_DSN="..." go run ./model/script`.
- On Linux with `lower_case_table_names=0`, table names are case-sensitive. Use the names as they were created.
- gorm.io/gen maps `JSON` and `ENUM` to `string` (a NULL-able column is therefore `*string`), `TINYINT(1)` to `bool`, and `UNSIGNED` integers to `uint32` / `uint64`. To force another type, edit the script and use `gen.FieldType`.

A project that uses the generated code against MySQL needs `gorm.io/driver/mysql` in its `go.mod` (`go get gorm.io/driver/mysql`).

### The gorm-gen script

Unless you pass `--no-script`, every run writes a Go program to `./model/script/main.go`. That program calls `gorm.io/gen` directly, with `GenerateModelAs` and `FieldRelate` for every selected table and every inferred relation. The header comments in the file are in Thai.

Commit the script next to the generated code so each relation has a visible source. You can add, remove, or retag relations in the script without running `ajm-gorm-gen` again, then regenerate entities and queries:

```bash
SCHEMA_GEN_DSN="host=localhost user=app dbname=mydb sslmode=disable" go run ./model/script
```

The script reads `SCHEMA_GEN_DSN` first and falls back to `DATABASE_URL`. The CLI itself only reads `-d` / `--dsn` and `SCHEMA_GEN_DSN`. It does not read `DATABASE_URL`.

Run the script from the module root (the directory that contains `go.mod`). Paths inside the script are relative, such as `model/query` and `model/entity`.

The script is `package main` in `model/script/`, beside `entity/` and `query/`. It does not collide with the `query` package and does not break `go build ./...`. Do not write a DSN or a password into this file.

### How relations are inferred

| Condition | Result |
| --- | --- |
| FK `employees.department_id -> departments.id` | `Employee.Department` is a pointer BelongsTo, and `Department.Employees` is a HasMany |
| The source columns are a primary key or a unique constraint (for example `profiles.employee_id` is the primary key) | The reverse side is a pointer HasOne (`Employee.Profile`) instead of a HasMany |
| A pure join table: exactly two columns, each a single-column foreign key (both keys may target the same table or two different tables), and the primary key, if present, is those two columns | Many2Many on both sides (`Employee.Projects`, `Project.Employees`). No entity is generated for the join table unless `--with-join-models` is set |
| A multi-column FK | BelongsTo / HasMany / HasOne still work. The tag is `foreignKey:a,b;references:x,y` |

Field names

- BelongsTo drops a trailing `_id`. `manager_id` becomes `Manager`, `author_id` becomes `Author`. With no `_id` suffix, or with a multi-column FK, the field uses the target struct name.
- HasMany is the plural of the source struct, such as `Employees`. When more than one FK runs from the same table to the same table, or the FK is a self reference, the name gains a `By` suffix from the column: `PostsByAuthor`, `PostsByEditor`, `EmployeesByManager`. A multi-column FK in that situation uses the constraint name instead of a column name.
- HasOne uses the singular source struct name, with the same `By...` suffix rules.
- A name that collides with a column or another relation on the same struct gains a `Rel` suffix, such as `OwnerRel`. Further collisions become `Rel2`, `Rel3`, and so on.
- Cycles (self references and mutual foreign keys) work. Every table gets a base struct first, and relations are attached in a second pass.

A real foreign-key constraint is required. A bare `user_id` column does not produce a relation.

### Limitations

- PostgreSQL and MySQL / MariaDB only. SQLite and SQL Server are not supported.
- MySQL is read one database at a time. Cross-database foreign keys are skipped.
- On PostgreSQL only constraints in `information_schema` are read. A unique index created with `CREATE UNIQUE INDEX` that is not a constraint is ignored, so that foreign key becomes HasMany rather than HasOne. MySQL unique indexes are constraints, so this does not apply there.
- Many2Many is only inferred for a pure join table whose foreign keys are single columns. A join table with extra columns, such as `created_at` or `role`, is a normal table and gets HasMany and BelongsTo on both sides.
- Nested relations such as `Employee.Department.Manager` are not generated on the query API, because each relation points at the base struct. Chain `Preload` through the GORM field names instead.
- Cross-schema foreign keys (PostgreSQL) and cross-database foreign keys (MySQL) are skipped and printed as `skipped:` lines. A foreign key whose target was excluded by `--tables` is skipped the same way.
- Two table names that collapse to the same struct, such as `user` and `users`, stop the run with an error.
- Views are not generated as entities.
- Files written by gorm.io/gen v0.3.29 repeat the header `Code generated by gorm.io/gen. DO NOT EDIT.` three times. That comes from the generator and does not break the build.
- The consuming module's `go.mod` needs `gorm.io/gen` and `gorm.io/plugin/dbresolver`. If a newer Go toolchain reports errors in `golang.org/x/tools` or `gorm.Stmt`, run `go get golang.org/x/tools@latest gorm.io/plugin/dbresolver@latest`.

### Demo schemas

PostgreSQL. `testdata/demo.sql` has departments, people, employees with a self reference, employee_profiles (a unique FK, so HasOne), posts with two FKs to people, and the `employee_projects` join table.

```bash
createdb schemagen_demo
psql -d schemagen_demo -f testdata/demo.sql
go run . -d "host=localhost dbname=schemagen_demo sslmode=disable" -o ./model --dry-run
```

MySQL. `testdata/demo_mysql.sql` has departments, users, authentication (a unique FK, so HasOne), sessions, roles, and the `user_roles` join table. The `active_users` view is not generated.

```bash
mysql -u root -p -e 'CREATE DATABASE schemagen_demo CHARACTER SET utf8mb4'
mysql -u root -p schemagen_demo < testdata/demo_mysql.sql
export SCHEMA_GEN_DSN="root:${DB_PASS}@tcp(127.0.0.1:3306)/schemagen_demo?charset=utf8mb4&parseTime=True&loc=Local"
go run . --driver mysql -o ./model --dry-run
```

### License

MIT. See [LICENSE](LICENSE).
