#!/bin/bash
cd "$( dirname "${BASH_SOURCE[0]}" )"
cd backend
pip install -r requirements.txt -i https://pypi.tuna.tsinghua.edu.cn/simple
uvicorn main:app --reload --host 0.0.0.0 --port 8000 &
BACKEND_PID=$!
cd ../frontend
npm install --registry=https://registry.npmmirror.com
npm run dev &
FRONTEND_PID=$!
trap "kill $BACKEND_PID $FRONTEND_PID; exit" INT TERM EXIT
wait
