# db2doc

Export MySQL database schema to beautiful Markdown documentation with Mermaid ER diagrams.

[English](#english) | [中文](#中文)

---

## English

### Features

- Export table structure: columns, types, defaults, comments
- Index and foreign key information
- `CREATE TABLE` DDL statements
- Table row counts
- Mermaid ER relationship diagrams
- Filter specific tables
- Output to file or stdout

### Installation

```bash
go install github.com/tingfengyinyue/db2doc@latest
```

Or download from [Releases](https://github.com/tingfengyinyue/db2doc/releases).

### Usage

```bash
# Basic usage
db2doc -u root -p 123456 -d mydb

# With DSN
db2doc --dsn "root:123456@tcp(127.0.0.1:3306)/mydb"

# Export specific tables
db2doc -u root -p 123456 -d mydb -t users,orders

# Output to file
db2doc -u root -p 123456 -d mydb -o schema.md

# Skip ER diagram
db2doc -u root -p 123456 -d mydb --no-er
```

### Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--host` | `-H` | 127.0.0.1 | MySQL host |
| `--port` | `-P` | 3306 | MySQL port |
| `--user` | `-u` | root | MySQL user |
| `--password` | `-p` | | MySQL password |
| `--db` | `-d` | | Database name (required) |
| `--dsn` | | | MySQL DSN (overrides host/port/user/password) |
| `--tables` | `-t` | | Comma-separated table names (default: all) |
| `--output` | `-o` | | Output file path (default: stdout) |
| `--no-er` | | false | Skip Mermaid ER diagram |

### Example Output

<details>
<summary>Click to expand</summary>

# Database: example_db

## ER Diagram

```mermaid
erDiagram
    orders }o--|| users : "fk_orders_user"
    users {
        bigint_20 id PK "User ID"
        varchar_50 name "Username"
        varchar_100 email "Email"
        datetime created_at "Created time"
    }
    orders {
        bigint_20 id PK "Order ID"
        bigint_20 user_id "User ID"
        decimal_10_2 amount "Order amount"
        datetime created_at "Created time"
    }
```

## Overview

| # | Table | Comment | Rows |
|---|-------|---------|------|
| 1 | orders | Order table | 5000 |
| 2 | users | User table | 1000 |

---

## users (User table)

### Columns

| # | Column | Type | Nullable | Default | Comment |
|---|--------|------|----------|---------|---------|
| 1 | **id** (PK) | bigint(20) | NO | | User ID auto_increment |
| 2 | name | varchar(50) | NO | | Username |
| 3 | email | varchar(100) | YES | NULL | Email |
| 4 | created_at | datetime | NO | CURRENT_TIMESTAMP | Created time |

### Indexes

| Index Name | Columns | Unique |
|------------|---------|--------|
| PRIMARY | id | YES |
| idx_email | email | YES |

</details>

---

## 中文

### 功能特性

- 导出表结构：字段名、类型、默认值、注释
- 索引和外键信息
- `CREATE TABLE` 建表语句
- 表数据行数统计
- Mermaid ER 关系图
- 支持筛选指定表
- 输出到文件或标准输出

### 安装

```bash
go install github.com/tingfengyinyue/db2doc@latest
```

或者从 [Releases](https://github.com/tingfengyinyue/db2doc/releases) 下载。

### 使用方法

```bash
# 基本用法
db2doc -u root -p 123456 -d mydb

# 使用 DSN 连接
db2doc --dsn "root:123456@tcp(127.0.0.1:3306)/mydb"

# 导出指定表
db2doc -u root -p 123456 -d mydb -t users,orders

# 输出到文件
db2doc -u root -p 123456 -d mydb -o schema.md

# 不生成 ER 图
db2doc -u root -p 123456 -d mydb --no-er
```

### 参数说明

| 参数 | 缩写 | 默认值 | 说明 |
|------|------|--------|------|
| `--host` | `-H` | 127.0.0.1 | MySQL 主机地址 |
| `--port` | `-P` | 3306 | MySQL 端口 |
| `--user` | `-u` | root | MySQL 用户名 |
| `--password` | `-p` | | MySQL 密码 |
| `--db` | `-d` | | 数据库名（必填） |
| `--dsn` | | | MySQL DSN 连接串（优先级高于 host/port/user/password） |
| `--tables` | `-t` | | 指定表名，逗号分隔（默认导出所有表） |
| `--output` | `-o` | | 输出文件路径（默认输出到终端） |
| `--no-er` | | false | 不生成 Mermaid ER 图 |

## License

MIT
