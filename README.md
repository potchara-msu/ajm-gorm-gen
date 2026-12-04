# ajm-gorm-gen

เครื่องมือ CLI ที่อ่าน schema ของ Postgres หรือ MySQL (รวม MariaDB) แล้วสร้าง entity ของ GORM (ชื่อ struct เป็นเอกพจน์) พร้อม relation และ query struct แบบ type-safe โดยเรียก [gorm.io/gen](https://github.com/go-gorm/gen) เป็น library ไม่ได้ shell ออกไป

ทำงานดังนี้

1. ต่อ Postgres หรือ MySQL แล้วอ่านตาราง คอลัมน์ primary key / unique และ foreign key จาก `information_schema`
2. สร้างกราฟความสัมพันธ์ในหน่วยความจำ (ตาราง = node, FK = edge) แล้วสรุป relation จากกราฟ
3. เรียก gorm.io/gen สร้าง entity, relation field และ query struct

## ติดตั้ง

```bash
go install github.com/potchara-msu/ajm-gorm-gen@latest
```

หรือรันโดยไม่ติดตั้ง

```bash
go run github.com/potchara-msu/ajm-gorm-gen@latest -d "postgres://user@localhost:5432/mydb?sslmode=disable" -o ./model
```

MySQL / MariaDB ใช้ `--driver mysql` (หรือให้เครื่องมือเดาจากรูปแบบ DSN) ดูหัวข้อ [MySQL](#mysql--mariadb)

(ยังไม่มีแท็กเวอร์ชัน `@latest` จะชี้ไปที่ commit ล่าสุดของสาขา `master`)

## วิธีใช้

ต้องรันจากโปรเจกต์ที่มี `go.mod` อยู่แล้ว เพราะ gorm gen ใช้ `go.mod` หา import path ของ package entity ที่ query code ต้อง import

```bash
# จาก root ของโปรเจกต์ที่มี go.mod
ajm-gorm-gen -d "postgres://user@localhost:5432/mydb?sslmode=disable" -o ./model
```

อย่าใส่รหัสผ่านใน command line ให้ตั้งผ่านตัวแปรแวดล้อมแทน เช่น `export PGPASSWORD=...` หรือส่ง DSN ผ่าน `SCHEMA_GEN_DSN`

```bash
export SCHEMA_GEN_DSN="host=localhost user=app dbname=mydb sslmode=disable"   # รหัสผ่านใช้ PGPASSWORD
ajm-gorm-gen -o ./model
```

ค่าเริ่มต้นของ `-o` คือ `./model` ซึ่งเป็นโฟลเดอร์รากของโมเดล เครื่องมือจะสร้าง `<out>/entity`, `<out>/query` และ `<out>/script/main.go` ค่าเริ่มต้นของ `--model-pkg` คือ `entity` จึงได้ `./model/entity`

### Flag

| Flag | ค่าเริ่มต้น | ความหมาย |
| --- | --- | --- |
| `-d`, `--dsn` | `$SCHEMA_GEN_DSN` | DSN ของ Postgres (`postgres://...` หรือ `key=value`) หรือของ MySQL (`user:pass@tcp(host:3306)/db?...`) |
| `--driver` | เดาจาก DSN | `postgres` หรือ `mysql` (รับ `mariadb` ด้วย) ถ้าไม่ระบุจะดูจากรูปแบบ DSN และถ้าเดาไม่ได้จะใช้ `postgres` |
| `-o`, `--out` | `./model` | โฟลเดอร์รากของโมเดล จะสร้าง `<out>/entity`, `<out>/query` และ `<out>/script/main.go` |
| `--model-pkg` | `entity` | ชื่อโฟลเดอร์ย่อยของ entity ภายใต้ `--out` (เช่น `entity` → `./model/entity`) |
| `--schema` | `public` | schema ของ Postgres ที่จะอ่าน (MySQL ไม่ใช้ ระบบอ่านฐานข้อมูลที่ระบุใน DSN) |
| `-t`, `--tables` | ทุกตาราง | เลือกเฉพาะบางตาราง คั่นด้วย comma |
| `--without-context` | `false` | สร้าง query API แบบไม่ต้องส่ง `context` (gen mode `WithoutContext`) |
| `--no-nullable-pointers` | `false` | ไม่แปลงคอลัมน์ที่เป็น NULL ได้ให้เป็น pointer |
| `--with-join-models` | `false` | สร้าง entity ให้ join table ล้วนด้วย |
| `--dry-run` | `false` | แสดงกราฟและ relation ที่อนุมานได้ แล้วหยุด ไม่สร้างไฟล์ |
| `--no-script` | `false` | ไม่สร้างสคริปต์ gorm-gen ที่ `<out>/script/main.go` |

### โครงสร้างไฟล์ที่ได้

```text
model/               # -o ./model
  entity/            # struct ของตาราง ชื่อเอกพจน์ + TableName() ชี้ไปที่ชื่อตารางเดิม
    department.gen.go
    employee.gen.go
    user_role.gen.go
  query/             # query struct แบบ type-safe
    gen.go           # query.Use(db), query.SetDefault(db), query.Department, ...
    department.gen.go
    employee.gen.go
  script/
    main.go          # สคริปต์ gorm.io/gen ที่สร้างชุดเดียวกัน เก็บลง git ได้
```

ถ้ายังใช้รูปแบบเดิม `-o ./model/query` เครื่องมือจะเตือนแล้วใช้โฟลเดอร์แม่ (`./model`) เป็นราก จะไม่สร้าง `model/query/query` ซ้อนข้างใน ให้เปลี่ยนเป็น `-o ./model` เพื่อไม่ให้เตือนอีก

ชื่อ struct ถูกกำหนดก่อนสร้าง (ผ่าน `GenerateModelAs`) จึงไม่มีการเปลี่ยนชื่อทีหลัง query struct ใช้ชื่อเดียวกับ entity เช่น

| ตาราง | struct | ไฟล์ |
| --- | --- | --- |
| `departments` | `Department` | `department.gen.go` |
| `user_roles` | `UserRole` | `user_role.gen.go` |
| `people` | `Person` | `person.gen.go` |

ตัวอย่างการใช้งาน

```go
q := query.Use(db)
dep, err := q.Department.WithContext(ctx).Preload(q.Department.Employees).First()
emp, err := q.Employee.WithContext(ctx).Preload(q.Employee.Projects).Preload(q.Employee.Manager).First()
```

## MySQL / MariaDB

ใช้ `--driver mysql` ส่ง DSN ในรูปแบบของ [go-sql-driver/mysql](https://github.com/go-sql-driver/mysql) ซึ่ง **ต้องระบุชื่อฐานข้อมูล** ท้าย DSN

```text
user:pass@tcp(127.0.0.1:3306)/db?charset=utf8mb4&parseTime=True&loc=Local
```

**อย่าใส่รหัสผ่านใน command line** (จะค้างใน shell history และโผล่ใน `ps`) ให้เก็บ DSN ไว้ในตัวแปรแวดล้อมแทน

```bash
# อ่านรหัสผ่านโดยไม่ echo แล้ว export เป็น DSN
read -rs DB_PASS && export SCHEMA_GEN_DSN="app:${DB_PASS}@tcp(127.0.0.1:3306)/mydb?charset=utf8mb4&parseTime=True&loc=Local"

ajm-gorm-gen --driver mysql -o ./model      # หรือไม่ใส่ --driver ก็ได้ เพราะ DSN แบบ user:pass@tcp(...)/db เดาเป็น mysql ให้
```

การเดา driver จาก DSN: `postgres://`, `postgresql://` หรือ `host=... dbname=...` เป็น Postgres ส่วน `user:pass@tcp(...)/db`, `user@unix(...)/db`, `user:pass@/db` และ `mysql://user:pass@host:3306/db` เป็น MySQL (รูปแบบ `mysql://` จะถูกแปลงเป็นรูปแบบของ driver ให้) ถ้าระบุ `--driver` เองจะใช้ค่าที่ระบุเสมอ

ส่วนที่ต่างจาก Postgres

- อ่านจาก `information_schema` ของฐานข้อมูลปัจจุบัน (`DATABASE()`) ตาราง คอลัมน์ PK, unique index และ FK (`KEY_COLUMN_USAGE` + `REFERENTIAL_CONSTRAINTS`) ใน MySQL unique index ทุกตัวเป็น constraint อยู่แล้ว จึงนับเป็น HasOne ได้ด้วย
- ค่า `COLUMN_DEFAULT` ที่เป็น NULL อ่านผ่าน `sql.NullString` จึงไม่ error
- `--schema` ไม่มีผลกับ MySQL (schema = database)
- สคริปต์ที่สร้างให้ใช้ `gorm.io/driver/mysql` และบันทึก driver ไว้ในไฟล์ (`const driverName = "mysql"` และบรรทัด `Driver: mysql` ในคอมเมนต์) รันซ้ำด้วย `SCHEMA_GEN_DSN="..." go run ./model/script`
- ตาราง MySQL บน Linux แยกตัวพิมพ์เล็กใหญ่ของชื่อตาราง (`lower_case_table_names=0`) ใช้ชื่อให้ตรงกับที่สร้าง

โปรเจกต์ที่ใช้โค้ดที่สร้างออกมากับ MySQL ต้องมี `gorm.io/driver/mysql` ใน `go.mod` (`go get gorm.io/driver/mysql`)

## สคริปต์ gorm-gen (`<out>/script`)

ทุกครั้งที่รัน (ถ้าไม่ได้ใส่ `--no-script`) เครื่องมือจะเขียนโปรแกรม Go ไว้ที่ `./model/script/main.go` ซึ่งเรียก `gorm.io/gen` โดยตรงด้วย `GenerateModelAs` และ `FieldRelate` ของทุกตารางและทุก relation ที่อนุมานได้

จุดประสงค์ของไฟล์นี้คือ

- เก็บลง git ควบคู่กับโค้ดที่ถูกสร้าง เพื่อให้เห็นว่าแต่ละ relation มาจากไหน
- แก้ relation เองในสคริปต์ได้ (เพิ่ม ลบ หรือปรับ tag) โดยไม่ต้องรัน ajm-gorm-gen ใหม่
- สร้าง entity และ query ซ้ำด้วยคำสั่ง

```bash
SCHEMA_GEN_DSN="host=localhost user=app dbname=mydb sslmode=disable" go run ./model/script
```

หรือใช้ `DATABASE_URL` แทน `SCHEMA_GEN_DSN` ได้ คำสั่งนี้ต้องรันจาก root ของโปรเจกต์ (โฟลเดอร์ที่มี `go.mod`) เพราะ path ในสคริปต์เป็นแบบ relative เช่น `model/query` และ `model/entity`

สคริปต์เป็น `package main` อยู่ในโฟลเดอร์ `model/script/` ซึ่งอยู่ข้างๆ `entity/` และ `query/` จึงไม่ปนกับ package `query` และไม่ทำให้ `go build ./...` ของโปรเจกต์พัง อย่าใส่ DSN หรือรหัสผ่านลงในไฟล์สคริปต์ ให้อ่านจากตัวแปรแวดล้อมเท่านั้น

## กฎการอนุมาน relation

| ตั้งแต่ | ได้ |
| --- | --- |
| FK `employees.department_id -> departments.id` | `Employee.Department` (BelongsTo, pointer) และ `Department.Employees` (HasMany) |
| FK ที่คอลัมน์ฝั่งต้นทางเป็น PK หรือ unique (เช่น `profiles.employee_id` เป็น PK) | ฝั่งปลายทางเป็น HasOne (`Employee.Profile`) แทน HasMany |
| join table ล้วน: มี 2 คอลัมน์พอดี เป็น FK คอลัมน์เดียวไปยัง 2 ตาราง และ PK (ถ้ามี) คือสองคอลัมน์นั้น | Many2Many ทั้งสองฝั่ง (`Employee.Projects`, `Project.Employees`) และไม่สร้าง entity ของ join table (เว้นแต่ใช้ `--with-join-models`) |
| FK แบบหลายคอลัมน์ | BelongsTo / HasMany / HasOne ใช้ได้ (tag เป็น `foreignKey:a,b;references:x,y`) |

กฎตั้งชื่อ field

- BelongsTo: ตัด `_id` ท้ายคอลัมน์ เช่น `manager_id` เป็น `Manager`, `author_id` เป็น `Author` ถ้าไม่มี `_id` ใช้ชื่อ struct ปลายทาง
- HasMany: พหูพจน์ของ struct ต้นทาง เช่น `Employees` ถ้ามี FK มากกว่าหนึ่งเส้นจากตารางเดียวกัน หรือเป็น self reference จะต่อท้ายด้วย `By<คอลัมน์>` เช่น `PostsByAuthor`, `PostsByEditor`, `EmployeesByManager`
- ถ้าชื่อซ้ำกับคอลัมน์หรือ relation อื่นใน struct เดียวกัน จะต่อท้ายด้วย `Rel` (เช่น `OwnerRel`)
- ลำดับตารางและ FK ที่วนกัน (self reference, FK ชี้กันไปมา) ใช้ได้ เพราะสร้าง struct พื้นฐานของทุกตารางก่อน แล้วค่อยใส่ relation ในรอบสอง

## ข้อจำกัด

- รองรับ Postgres และ MySQL / MariaDB เท่านั้น (SQLite, SQL Server ยังไม่รองรับ) MySQL ยังไม่มีตัวเลือกอ่านหลาย database ในรอบเดียว และ FK ข้าม database ถูกข้าม
- คอลัมน์ `JSON` ของ MySQL ได้ `*string` และ `TINYINT(1)` ได้ `bool` ตามที่ gorm.io/gen แปลง ถ้าต้องการชนิดอื่นให้แก้ในสคริปต์ด้วย `gen.FieldType`
- อ่านแค่ constraint ใน `information_schema` (Postgres) unique index ที่สร้างด้วย `CREATE UNIQUE INDEX` (ไม่ใช่ constraint) จะไม่ถูกนับ ทำให้ FK นั้นถูกมองเป็น HasMany แทน HasOne
- DB ต้องประกาศ FK constraint จริง ถ้ามีแค่คอลัมน์ `user_id` เฉยๆ จะไม่เกิด relation
- Many2Many รองรับเฉพาะ join table ล้วนที่ FK คอลัมน์เดียว join table ที่มีคอลัมน์เพิ่ม (เช่น `created_at`, `role`) จะถือเป็นตารางปกติ ได้ HasMany/BelongsTo สองข้าง
- relation ซ้อน (เช่น `Employee.Department.Manager` ในฝั่ง query) ไม่ถูกสร้าง เพราะ relation ชี้ไปที่ struct พื้นฐาน; ใช้ `Preload` ซ้อนผ่านชื่อ field ของ GORM แทนได้
- FK ข้าม schema ถูกข้าม (จะแสดงเป็น `skipped:` ตอนรัน)
- ชื่อตารางสองชื่อที่ได้ struct เดียวกัน (เช่น `user` กับ `users`) ทำให้หยุดพร้อม error
- ทุกไฟล์ที่ gorm gen สร้างมี header `Code generated` ซ้ำสามบรรทัด เป็นพฤติกรรมของ gorm.io/gen v0.3.29 ไม่เป็นปัญหาตอน build
- `go.mod` ของโปรเจกต์ที่ใช้โค้ดที่สร้างออกมา ต้องมี `gorm.io/gen` และ `gorm.io/plugin/dbresolver` ถ้า build ด้วย Go รุ่นใหม่แล้วเจอ error ใน `golang.org/x/tools` หรือ `gorm.Stmt` ให้รัน `go get golang.org/x/tools@latest gorm.io/plugin/dbresolver@latest`

## ลองกับ schema ตัวอย่าง

Postgres

```bash
createdb schemagen_demo
psql -d schemagen_demo -f testdata/demo.sql
go run . -d "host=localhost dbname=schemagen_demo sslmode=disable" -o ./model --dry-run
```

MySQL (`testdata/demo_mysql.sql` มี departments, users, authentication (unique FK), sessions, roles และ join table `user_roles`)

```bash
mysql -u root -p -e 'CREATE DATABASE schemagen_demo CHARACTER SET utf8mb4'
mysql -u root -p schemagen_demo < testdata/demo_mysql.sql
export SCHEMA_GEN_DSN="root:${DB_PASS}@tcp(127.0.0.1:3306)/schemagen_demo?charset=utf8mb4&parseTime=True&loc=Local"
go run . --driver mysql -o ./model --dry-run
```

## สัญญาอนุญาต

MIT ดูที่ [LICENSE](LICENSE) ส่วนตัวช่วยตั้งชื่อใน `internal/naming` ดัดแปลงมาจาก [potchara-msu/gorm-model-generator](https://github.com/potchara-msu/gorm-model-generator) ซึ่งเป็น fork ของ [ekobayong/gorm-model-generator](https://github.com/ekobayong/gorm-model-generator) (MIT, Copyright 2026 Eko Bayong)
