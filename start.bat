@echo off
chcp 65001 > nul
echo 正在启动 服务器租赁管理系统
start "后端" cmd /k "cd backend && pip install -r requirements.txt -i https://pypi.tuna.tsinghua.edu.cn/simple && uvicorn main:app --reload --host 127.0.0.1 --port 8000"
start "前端" cmd /k "cd frontend && npm install --registry=https://registry.npmmirror.com && npm run dev"
echo 启动指令已发送！
pause
