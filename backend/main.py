from fastapi import FastAPI, HTTPException
from fastapi.middleware.cors import CORSMiddleware
from pydantic import BaseModel
from typing import Optional
import pymysql

app = FastAPI()

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_methods=["*"],
    allow_headers=["*"],
)

# 务必修改为你的真实密码
DB_CONFIG = {
    "host": "localhost",
    "user": "root",
    "password": "NJU.edu@2026", 
    "database": "server_rental",
    "cursorclass": pymysql.cursors.DictCursor,
    "charset": "utf8mb4"
}

# --- 数据模型 ---
class UserAuth(BaseModel):
    username: str
    password: str

class PasswordUpdate(BaseModel):
    user_id: int
    old_password: str
    new_password: str

class SettingsBase(BaseModel):
    platform_name: str
    copyright: str
    bg_image: str
    company_intro: str    # 新增
    enterprise_desc: str  # 新增
    contact_info: str     # 新增

class ServerBase(BaseModel):
    name: str
    cpu: str
    gpu: str
    memory: str
    bandwidth: str
    defense: str
    price_monthly: float

class ApplicationBase(BaseModel):
    server_id: int
    user_id: int
    customer_name: str
    contact: str
    usage_desc: str
    duration_months: int

class StatusUpdate(BaseModel):
    status: str
    assigned_info: Optional[str] = None

# ==================== 认证与用户接口 ====================

@app.post("/api/register")
def register_user(data: UserAuth):
    conn = pymysql.connect(**DB_CONFIG)
    try:
        with conn.cursor() as cursor:
            sql = "INSERT INTO users (username, password, role) VALUES (%s, %s, 'user')"
            cursor.execute(sql, (data.username, data.password))
            conn.commit()
        return {"message": "注册成功"}
    except pymysql.err.IntegrityError:
        raise HTTPException(status_code=400, detail="用户名已存在")
    finally:
        conn.close()

@app.post("/api/login")
def login_user(data: UserAuth):
    conn = pymysql.connect(**DB_CONFIG)
    with conn.cursor() as cursor:
        cursor.execute("SELECT id, username, role FROM users WHERE username=%s AND password=%s", (data.username, data.password))
        user = cursor.fetchone()
    conn.close()
    
    if user:
        return {"success": True, "user": user}
    raise HTTPException(status_code=401, detail="账号或密码错误")

@app.put("/api/admin/password")
def update_password(req: PasswordUpdate):
    conn = pymysql.connect(**DB_CONFIG)
    try:
        with conn.cursor() as cursor:
            # 验证旧密码
            cursor.execute("SELECT id FROM users WHERE id=%s AND password=%s", (req.user_id, req.old_password))
            if not cursor.fetchone():
                raise HTTPException(status_code=400, detail="原密码错误")
            # 更新新密码
            cursor.execute("UPDATE users SET password=%s WHERE id=%s", (req.new_password, req.user_id))
            conn.commit()
        return {"message": "密码修改成功，请重新登录"}
    finally:
        conn.close()

# ==================== 全局配置接口 ====================

@app.get("/api/settings")
def get_settings():
    conn = pymysql.connect(**DB_CONFIG)
    with conn.cursor() as cursor:
        cursor.execute("SELECT * FROM settings WHERE id=1")
        data = cursor.fetchone()
    conn.close()
    return data or {"platform_name": "算力平台租赁系统", "copyright": "", "bg_image": ""}

@app.put("/api/admin/settings")
def update_settings(req: SettingsBase):
    conn = pymysql.connect(**DB_CONFIG)
    with conn.cursor() as cursor:
        sql = """UPDATE settings SET platform_name=%s, copyright=%s, bg_image=%s, 
                 company_intro=%s, enterprise_desc=%s, contact_info=%s WHERE id=1"""
        cursor.execute(sql, (req.platform_name, req.copyright, req.bg_image, 
                             req.company_intro, req.enterprise_desc, req.contact_info))
        conn.commit()
    conn.close()
    return {"message": "平台设置已更新"}
# ==================== 业务接口 ====================

@app.get("/api/servers")
def get_servers():
    conn = pymysql.connect(**DB_CONFIG)
    with conn.cursor() as cursor:
        cursor.execute("SELECT * FROM servers ORDER BY id DESC")
        data = cursor.fetchall()
    conn.close()
    return data

@app.post("/api/applications")
def submit_application(app_data: ApplicationBase):
    conn = pymysql.connect(**DB_CONFIG)
    with conn.cursor() as cursor:
        sql = "INSERT INTO applications (server_id, user_id, customer_name, contact, usage_desc, duration_months) VALUES (%s, %s, %s, %s, %s, %s)"
        cursor.execute(sql, (app_data.server_id, app_data.user_id, app_data.customer_name, app_data.contact, app_data.usage_desc, app_data.duration_months))
        conn.commit()
    conn.close()
    return {"message": "申请提交成功"}

@app.get("/api/user/{user_id}/applications")
def get_user_applications(user_id: int):
    conn = pymysql.connect(**DB_CONFIG)
    with conn.cursor() as cursor:
        sql = """SELECT a.*, s.name as server_name FROM applications a 
                 LEFT JOIN servers s ON a.server_id = s.id 
                 WHERE a.user_id = %s ORDER BY a.created_at DESC"""
        cursor.execute(sql, (user_id,))
        data = cursor.fetchall()
    conn.close()
    return data

# ==================== 管理员业务接口 ====================

@app.get("/api/admin/stats")
def get_admin_stats():
    conn = pymysql.connect(**DB_CONFIG)
    with conn.cursor() as cursor:
        cursor.execute("SELECT COUNT(*) as total FROM applications")
        total = cursor.fetchone()['total']
        cursor.execute("SELECT COUNT(*) as pending FROM applications WHERE status='Pending'")
        pending = cursor.fetchone()['pending']
        cursor.execute("SELECT COUNT(*) as approved FROM applications WHERE status='Approved'")
        approved = cursor.fetchone()['approved']
    conn.close()
    return {"total": total, "pending": pending, "approved": approved}

@app.get("/api/admin/applications")
def get_all_applications():
    conn = pymysql.connect(**DB_CONFIG)
    with conn.cursor() as cursor:
        sql = """SELECT a.*, s.name as server_name FROM applications a 
                 LEFT JOIN servers s ON a.server_id = s.id ORDER BY a.created_at DESC"""
        cursor.execute(sql)
        data = cursor.fetchall()
    conn.close()
    return data

@app.put("/api/admin/applications/{app_id}")
def update_app_status(app_id: int, req: StatusUpdate):
    conn = pymysql.connect(**DB_CONFIG)
    with conn.cursor() as cursor:
        sql = "UPDATE applications SET status=%s, assigned_info=%s WHERE id=%s"
        cursor.execute(sql, (req.status, req.assigned_info, app_id))
        conn.commit()
    conn.close()
    return {"message": "状态更新成功"}

@app.delete("/api/admin/applications/{app_id}")
def delete_application(app_id: int):
    """管理员彻底删除工单记录"""
    conn = pymysql.connect(**DB_CONFIG)
    with conn.cursor() as cursor:
        cursor.execute("DELETE FROM applications WHERE id=%s", (app_id,))
        conn.commit()
    conn.close()
    return {"message": "工单删除成功"}

@app.post("/api/admin/servers")
def add_server(server: ServerBase):
    conn = pymysql.connect(**DB_CONFIG)
    with conn.cursor() as cursor:
        sql = "INSERT INTO servers (name, cpu, gpu, memory, bandwidth, defense, price_monthly) VALUES (%s, %s, %s, %s, %s, %s, %s)"
        cursor.execute(sql, (server.name, server.cpu, server.gpu, server.memory, server.bandwidth, server.defense, server.price_monthly))
        conn.commit()
    conn.close()
    return {"message": "商品添加成功"}

@app.put("/api/admin/servers/{server_id}")
def update_server(server_id: int, server: ServerBase):
    conn = pymysql.connect(**DB_CONFIG)
    with conn.cursor() as cursor:
        sql = """UPDATE servers SET name=%s, cpu=%s, gpu=%s, memory=%s, 
                 bandwidth=%s, defense=%s, price_monthly=%s WHERE id=%s"""
        cursor.execute(sql, (server.name, server.cpu, server.gpu, server.memory, server.bandwidth, server.defense, server.price_monthly, server_id))
        conn.commit()
    conn.close()
    return {"message": "商品更新成功"}

@app.delete("/api/admin/servers/{server_id}")
def delete_server(server_id: int):
    conn = pymysql.connect(**DB_CONFIG)
    with conn.cursor() as cursor:
        cursor.execute("DELETE FROM servers WHERE id=%s", (server_id,))
        conn.commit()
    conn.close()
    return {"message": "商品删除成功"}
