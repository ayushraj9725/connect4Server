@echo off
echo Starting Server... > C:\Users\ayush\OneDrive\Desktop\Game\server\server_log.txt
go version >> C:\Users\ayush\OneDrive\Desktop\Game\server\server_log.txt 2>&1
go run main.go >> C:\Users\ayush\OneDrive\Desktop\Game\server\server_log.txt 2>&1
echo Server Exited with %errorlevel% >> C:\Users\ayush\OneDrive\Desktop\Game\server\server_log.txt
