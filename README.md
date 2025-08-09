# Hospital Agnos - วิธีทดสอบระบบ

## เตรียมเครื่องมือ
- ติดตั้ง Docker และ Docker Compose ให้เรียบร้อย
- Clone โปรเจคนี้มาที่เครื่อง

## ขั้นตอนการรันระบบ

1. เปิดเทอร์มินัล ไปที่โฟลเดอร์โปรเจค
2. ตรวจสอบไฟล์ `.env` ว่ามีค่าประมาณนี้ (หรือใช้ไฟล์ตัวอย่างที่ให้มา)
   ```
   APP_PORT=8080
   HOSPITAL_A_API_URL=http://mock:9001/api/v1
   JWT_SECRET=your_jwt_secret
   DB_HOST=db
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=postgres
   DB_NAME=hospital
   ```
3. สั่งรันทุก service ด้วยคำสั่ง
   ```
   docker-compose up --build
   ```
   รอจนทุก container ขึ้นครบ (ดู log ว่า mock กับ middleware ขึ้นแล้ว)

## วิธีทดสอบ API

### 1. ขอ Token
- ใช้ Postman หรือ curl
- ส่ง POST ไปที่ `http://localhost:8080/api/v1/staff/login`
- ตัวอย่าง body:
  ```json
  {
    "username": "test",
    "password": "test",
    "hospital": "hospital-a"
  }
  ```
- จะได้ JWT token กลับมา

### 2. ค้นหาผู้ป่วยด้วย HN
- ส่ง GET ไปที่ `http://localhost:8080/api/v1/patient/search/1000000001`
- ใส่ header
  ```
  Authorization: Bearer <token>
  ```
- จะได้ข้อมูลผู้ป่วย mock กลับมา

### 3. ดูผู้ป่วยทั้งหมด
- ส่ง GET ไปที่ `http://localhost:8080/api/v1/patient`
- ใส่ header เหมือนเดิม

## หมายเหตุ
- ถ้าเจอ error ว่า connect refused หรือ 404 ให้เช็คว่า mock server รันอยู่และ baseURL ใน .env ถูกต้อง
- ถ้าอยากแก้ไขข้อมูล mock ให้ไปแก้ที่ `hospital-a-mock/internal/mock/hospital_a.go`
- จบงานแล้วกด `Ctrl+C` เพื่อหยุด แล้วสั่ง `docker-compose down



## API SPEC

### 1. POST `/api/v1/staff/login`
**คำอธิบาย:**  
ล็อกอินเพื่อขอ JWT Token

**Request Body (JSON):**
```json
{
  "username": "string",
  "password": "string",
  "hospital": "string"
}
```

**Response (200):**
```json
{
  "success": true,
  "message": "Login successful",
  "token": "<jwt_token>"
}
```
**Response (401):**
```json
{
  "success": false,
  "message": "Login failed",
  "errors": ["invalid credentials"]
}
```

---

### 2. GET `/api/v1/patient/search/{hn}`
**คำอธิบาย:**  
ค้นหาผู้ป่วยด้วย HN (Hospital Number)  
**Authentication:**  
ต้องใส่ Header  
```
Authorization: Bearer <jwt_token>
```

**Response (200):**
```json
{
  "success": true,
  "message": "Patients found",
  "data": {
    "count": 1,
    "hospital": "Hospital A",
    "patients": [
      {
        "id": "string",
        "first_name_th": "string",
        "middle_name_th": "string",
        "last_name_th": "string",
        "first_name_en": "string",
        "middle_name_en": "string",
        "last_name_en": "string",
        "date_of_birth": "YYYY-MM-DD",
        "patient_hn": "string",
        "national_id": "string",
        "passport_id": "string",
        "phone_number": "string",
        "email": "string",
        "gender": "string",
        "hospital": "string",
        "created_at": "datetime",
        "updated_at": "datetime"
      }
    ],
    "staff_id": "string"
  },
  "timestamp": "datetime"
}
```
**Response (404/400/401):**
```json
{
  "success": false,
  "message": "Search failed",
  "errors": ["reason"],
  "timestamp": "datetime"
}
```

---

### 3. GET `/api/v1/patient`
**คำอธิบาย:**  
ดึงข้อมูลผู้ป่วยทั้งหมด  
**Authentication:**  
ต้องใส่ Header  
```
Authorization: Bearer <jwt_token>
```

**Response (200):**
```json
{
  "success": true,
  "message": "Patients found",
  "data": {
    "count": 10,
    "hospital": "Hospital A",
    "patients": [
      {
        "id": "string",
        "first_name_th": "string",
        "middle_name_th": "string",
        "last_name_th": "string",
        "first_name_en": "string",
        "middle_name_en": "string",
        "last_name_en": "string",
        "date_of_birth": "YYYY-MM-DD",
        "patient_hn": "string",
        "national_id": "string",
        "passport_id": "string",
        "phone_number": "string",
        "email": "string",
        "gender": "string",
        "hospital": "string",
        "created_at": "datetime",
        "updated_at": "datetime"
      }
      // ...more patients
    ],
    "staff_id": "string"
  },
  "timestamp": "datetime"
}
```
**Response (401):**
```json
{
  "success": false,
  "message": "Unauthorized",
  "errors": ["Authorization header required"],
  "timestamp": "datetime"
}
```

---

**หมายเหตุ:**  
- ทุก API ที่ต้องการข้อมูลผู้ป่วย ต้องแนบ JWT token ใน header
- ข้อมูล field อาจเป็น