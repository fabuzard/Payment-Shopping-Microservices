1. **Enable Compute Engine API**: Pastikan **Compute Engine API** sudah diaktifkan di proyek Google Cloud Anda.
2. **Create VM Instance**:
    - Buka menu **"Compute Engine"** > **"VM instances"**.
    - Klik **"CREATE INSTANCE"**.
3. **Machine Configuration**:
    - **Name**: Beri nama untuk VM Anda (contoh: `app-server-1`).
    - **Region**: Pilih region yang sama atau terdekat dengan region cluster MongoDB Atlas Anda.
4. **Networking**:
    - Pada bagian **"Firewall"**, centang **"Allow HTTP traffic"** dan **"Allow HTTPS traffic"**.
5. **Create**: Klik **"Create"** dan tunggu beberapa saat hingga VM selesai dibuat.
6. **Connect via SSH**: Setelah VM berstatus *Running*, klik tombol **"SSH"** untuk membuka terminal dan menghubungkan ke VM. Klik **"Authorize"** jika diminta.

---

## Application Deployment 🚀

Setelah terhubung ke VM melalui SSH, lakukan langkah-langkah berikut untuk men-deploy aplikasi.

1. **Update System**:
    
    ```bash
    sudo apt update
    
    ```
    
2. **Install Docker & Docker Compose**:
    
    ```bash
    # Install Docker
    sudo apt install -y docker.io
    sudo systemctl enable docker
    sudo systemctl start docker
    docker --version
    
    # Install Docker Compose
    sudo apt install -y docker-compose
    
    ```

3.**Setup Git** :
    #pastikan git terinstall
    Pada github setup token untuk akses pada VM
    gunakan git clone pada repo
    masukan username dan token

3.**Setup Docker** :
    cd ke dalam folder project
    jalankan docker compose up
    pastikan semua service berjalan


## Firewall and Network Configuration 🌐

Konfigurasi firewall di GCP dan akses jaringan di MongoDB Atlas agar keduanya dapat berkomunikasi.

### 1. Google Cloud Firewall Rule

Buat aturan firewall untuk mengizinkan trafik masuk ke port aplikasi Anda (misalnya, port `8000`).

1. Buka **"VPC network"** > **"Firewall"** di Google Cloud Console.
2. Klik **"CREATE FIREWALL RULE"**.
3. **Configuration**:
    - **Name**: Beri nama yang deskriptif (contoh: `allow-port-8000`).
    - **Targets**: Pilih **"All instances in the network"** atau targetkan VM spesifik dengan tag.
    - **Source filter**: Set ke `0.0.0.0/0` untuk mengizinkan akses dari IP manapun.
    - **Protocols and ports**: Pilih **"Specified protocols and ports"**, centang **TCP**, dan masukkan port aplikasi Anda, contoh: `8000`.
4. Klik **"Create"**.

### 2. MongoDB Atlas Network Access

Tambahkan IP eksternal VM Anda ke daftar akses jaringan di MongoDB Atlas.

1. **Copy External IP**: Kembali ke halaman **"VM Instances"** di GCP dan salin **External IP** dari VM Anda.
2. **Add IP to Atlas**:
    - Buka dashboard MongoDB Atlas.
    - Pilih **"Network Access"** dari menu di sebelah kiri.
    - Klik **"ADD IP ADDRESS"**.
    - Paste **External IP** VM Anda ke dalam kolom yang tersedia dan berikan deskripsi.
    - Klik **"Confirm"**.


