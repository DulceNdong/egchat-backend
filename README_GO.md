# EGCHAT Backend API - Go Version

Backend API para EGCHAT construido con Go y Supabase.

## 🚀 Despliegue en Render

### Variables de Entorno Requeridas
```
SUPABASE_URL=https://fjtoxjcuyfapeprniink.supabase.co
SUPABASE_SERVICE_KEY=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc3MiOiJzdXBhYmFzZSIsInJlZiI6ImZqdG94amN1eWZhcGVwcm5paW5rIiwicm9sZSI6InNlcnZpY2Vfcm9sZSIsImlhdCI6MTc3NTMxMjQxMywiZXhwIjoyMDkwODg4NDEzfQ.MpI67gnRfcnMCFCvOgg0OJet-wHRaSPjMg-AmP0v2cY
PORT=8080
```

### Endpoints
- `GET /` - Mensaje de bienvenida
- `GET /health` - Health check
- `GET /debug` - Información de depuración
- `POST /api/auth/register` - Registro de usuarios
- `POST /api/auth/login` - Login de usuarios
- `GET /api/wallet/balance` - Consultar saldo
- `POST /api/wallet/deposit` - Depositar fondos
- `POST /api/lia/chat` - Chat con LIA-25

## 🔧 Desarrollo Local
```bash
# Instalar dependencias
go mod tidy

# Ejecutar servidor
go run main.go

# Compilar para producción
go build -o bin/app .
```
