# GitHub User Activity CLI

A simple **Command Line Interface (CLI)** tool untuk mengambil dan menampilkan aktivitas terbaru dari seorang pengguna GitHub langsung di terminal.  
Project ini dibuat berdasarkan tantangan **GitHub User Activity** di roadmap.sh. :contentReference[oaicite:0]{index=0}

🔗 Referensi project:  
https://roadmap.sh/projects/github-user-activity :contentReference[oaicite:1]{index=1}

---

## 📌 Deskripsi

CLI ini akan menjalankan:

- Menerima **username GitHub** sebagai argumen  
- Mengambil aktivitas publik terbaru pengguna via **GitHub API**
- Menampilkan aktivitas tersebut di terminal dalam format yang mudah dibaca

Aktivitas mencakup event seperti push commit, issue, pull request, star, fork, dll. :contentReference[oaicite:2]{index=2}

---

## 🧰 Teknologi

Tergantung bahasa pemrograman pilihanmu (Go, Python, JavaScript, Shell, dsb), tetapi inti konsepnya:

- **CLI** untuk input username  
- **HTTP request** ke GitHub API  
- **Parsing JSON** dari respon API  
- **Render output** di terminal

Contoh API endpoint yang digunakan:  
