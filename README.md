# Database Migration

Aplikasi ini digunakan untuk melakukan migrasi data dari database lama ke database baru menggunakan bahasa Go.
Migrasi dilakukan secara bertahap (batching) dan efisien, aman untuk jutaan data.

## ☸️ Installation

Follow these steps to install and set up the migration:

1. **Clone the repository:**

   ```bash
   git clone https://github.com/anggeldwi/database-migration

   ```

2. **Move to Cloned Repository Folder**

   ```bash
   cd database-migration

   ```

3. **Update dependecies**

   ```bash
   go mod tidy

   ```

4. **Create a database**

5. **Copy `.env.example` to `.env`**

   ```bash
   cp .env.example .env

   ```

6. **Configure your `.env`**
7. **Run app**
8. ```bash
   go run main.go
   ```