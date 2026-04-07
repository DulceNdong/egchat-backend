package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

// Estructuras de datos
type User struct {
	ID          int       `json:"id"`
	Phone       string    `json:"phone"`
	FullName    string    `json:"full_name"`
	PasswordHash string    `json:"password_hash,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	LastLogin   *time.Time `json:"last_login,omitempty"`
}

type Wallet struct {
	UserID   int    `json:"user_id"`
	Balance  int    `json:"balance"`
	Currency string `json:"currency"`
}

type Transaction struct {
	ID         int        `json:"id"`
	UserID     int        `json:"user_id"`
	Type       string     `json:"type"`
	Amount     int        `json:"amount"`
	Method     string     `json:"method"`
	Reference  string     `json:"reference"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
}

type RechargeCode struct {
	Code      string     `json:"code"`
	Amount    int        `json:"amount"`
	Used      bool       `json:"used"`
	UsedBy    *int       `json:"used_by,omitempty"`
	UsedAt    *time.Time `json:"used_at,omitempty"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

type LIAConversation struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Message   string    `json:"message"`
	Reply     string    `json:"reply"`
	CreatedAt time.Time `json:"created_at"`
}

type Response struct {
	Message string `json:"message"`
	Status  string `json:"status"`
	Version string `json:"version"`
}

type HealthResponse struct {
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
	Database  string `json:"database"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type BalanceResponse struct {
	Balance  int    `json:"balance"`
	Currency string `json:"currency"`
}

type TransactionResponse struct {
	Transactions []Transaction `json:"transactions"`
	Total        int          `json:"total"`
}

type LIAResponse struct {
	Reply     string    `json:"reply"`
	Timestamp time.Time `json:"timestamp"`
}

// Variables globales
var (
	jwtSecret = "egchat_secret_2026"
	users       = make(map[string]User)      // phone -> user
	wallets     = make(map[int]Wallet)     // user_id -> wallet
	transactions = make(map[int][]Transaction) // user_id -> transactions
	rechargeCodes = make(map[string]RechargeCode)
	conversations = make(map[int][]LIAConversation) // user_id -> conversations
	nextUserID = 1
	nextTxID   = 1
	nextConvID = 1
)

func init() {
	// Cargar variables de entorno
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}
	
	if secret := os.Getenv("JWT_SECRET"); secret != "" {
		jwtSecret = secret
	}
	
	// Inicializar datos de prueba
	initializeTestData()
}

func initializeTestData() {
	// Crear códigos de recarga de prueba
	testCodes := []RechargeCode{
		{Code: "1234-5678-9012-3456", Amount: 5000, Used: false},
		{Code: "9876-5432-1098-7654", Amount: 10000, Used: false},
		{Code: "5555-6666-7777-8888", Amount: 20000, Used: false},
	}
	
	for _, code := range testCodes {
		rechargeCodes[code.Code] = code
	}
	
	log.Println("✅ Base de datos en memoria inicializada con datos de prueba")
}

func main() {
	// Configurar Gin
	r := gin.Default()

	// Middleware CORS
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Middleware de autenticación JWT
	authMiddleware := func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "Token requerido"})
			c.Abort()
			return
		}

		// Remover "Bearer " del token
		token = strings.Replace(token, "Bearer ", "", 1)
		
		// Validar token (simplificado - en producción usar JWT real)
		userID, err := validateToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "Token inválido o expirado"})
			c.Abort()
			return
		}

		c.Set("userID", userID)
		c.Next()
	}

	// Routes básicas
	r.GET("/", func(c *gin.Context) {
		response := Response{
			Message: "EGCHAT API funcionando!",
			Status:  "active",
			Version: "2.0.0",
		}
		c.JSON(http.StatusOK, response)
	})

	r.GET("/health", func(c *gin.Context) {
		health := HealthResponse{
			Status:    "ok",
			Timestamp: time.Now().Format(time.RFC3339),
			Database:  "memory (test mode)",
		}
		c.JSON(http.StatusOK, health)
	})

	r.GET("/debug", func(c *gin.Context) {
		debug := gin.H{
			"supabase_url": func() string {
				if os.Getenv("SUPABASE_URL") != "" {
					return "✅ set"
				}
				return "❌ missing"
			}(),
			"supabase_key": func() string {
				if os.Getenv("SUPABASE_SERVICE_KEY") != "" {
					return "✅ set"
				}
				return "❌ missing"
			}(),
			"jwt_secret": func() string {
				if os.Getenv("JWT_SECRET") != "" {
					return "✅ set"
				}
				return "❌ missing"
			}(),
			"node_env": os.Getenv("NODE_ENV"),
			"port":     os.Getenv("PORT"),
			"users_count": len(users),
			"codes_count": len(rechargeCodes),
		}
		c.JSON(http.StatusOK, debug)
	})

	// API Routes
	api := r.Group("/api")
	{
		// AUTH
		auth := api.Group("/auth")
		{
			auth.POST("/register", handleRegister)
			auth.POST("/login", handleLogin)
			auth.GET("/me", authMiddleware, handleGetMe)
			auth.POST("/logout", authMiddleware, handleLogout)
		}

		// WALLET
		wallet := api.Group("/wallet")
		wallet.Use(authMiddleware)
		{
			wallet.GET("/balance", handleGetBalance)
			wallet.GET("/transactions", handleGetTransactions)
			wallet.POST("/deposit", handleDeposit)
			wallet.POST("/withdraw", handleWithdraw)
			wallet.POST("/transfer", handleTransfer)
			wallet.POST("/recharge-code", handleRechargeCode)
		}

		// LIA-25
		lia := api.Group("/lia")
		lia.Use(authMiddleware)
		{
			lia.POST("/chat", handleLiaChat)
		}

		// USER
		user := api.Group("/user")
		user.Use(authMiddleware)
		{
			user.GET("/profile", handleGetProfile)
			user.PUT("/profile", handleUpdateProfile)
			user.POST("/change-password", handleChangePassword)
		}
	}

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 EGCHAT API en http://localhost:%s", port)
	log.Printf("   Base de datos: Memoria (modo prueba)")
	log.Printf("   Auth:   POST /api/auth/register | /api/auth/login")
	log.Printf("   Wallet: GET  /api/wallet/balance | POST /api/wallet/deposit")
	log.Printf("   Lia-25: POST /api/lia/chat")

	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

// Implementación de handlers (funcionalidad completa)
func handleRegister(c *gin.Context) {
	var req struct {
		Phone    string `json:"phone"`
		Password string `json:"password"`
		FullName string `json:"full_name"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Datos inválidos"})
		return
	}

	if req.Phone == "" || req.Password == "" || req.FullName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "phone, password y full_name son requeridos"})
		return
	}

	// Verificar si ya existe
	if _, exists := users[req.Phone]; exists {
		c.JSON(http.StatusConflict, gin.H{"message": "El teléfono ya está registrado"})
		return
	}

	// Crear usuario
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	user := User{
		ID:          nextUserID,
		Phone:       req.Phone,
		FullName:    req.FullName,
		PasswordHash: string(hashedPassword),
		CreatedAt:   time.Now(),
	}
	users[req.Phone] = user
	nextUserID++

	// Crear wallet inicial
	wallets[user.ID] = Wallet{
		UserID:   user.ID,
		Balance:  5000,
		Currency: "XAF",
	}

	// Generar token (simplificado)
	token := fmt.Sprintf("token_%d_%d", user.ID, time.Now().Unix())

	response := AuthResponse{
		Token: token,
		User:  User{
			ID:       user.ID,
			Phone:    user.Phone,
			FullName: user.FullName,
			CreatedAt: user.CreatedAt,
		},
	}

	c.JSON(http.StatusCreated, response)
}

func handleLogin(c *gin.Context) {
	var req struct {
		Phone    string `json:"phone"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Datos inválidos"})
		return
	}

	if req.Phone == "" || req.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "phone y password son requeridos"})
		return
	}

	user, exists := users[req.Phone]
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Credenciales incorrectas"})
		return
	}

	// Verificar password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Credenciales incorrectas"})
		return
	}

	// Actualizar último login
	now := time.Now()
	users[req.Phone] = User{
		ID:          user.ID,
		Phone:       user.Phone,
		FullName:    user.FullName,
		PasswordHash: user.PasswordHash,
		CreatedAt:   user.CreatedAt,
		LastLogin:   &now,
	}

	// Generar token
	token := fmt.Sprintf("token_%d_%d", user.ID, time.Now().Unix())

	response := AuthResponse{
		Token: token,
		User:  User{
			ID:       user.ID,
			Phone:    user.Phone,
			FullName: user.FullName,
		},
	}

	c.JSON(http.StatusOK, response)
}

func validateToken(token string) (int, error) {
	// Validación simplificada - en producción usar JWT real
	if strings.HasPrefix(token, "token_") {
		parts := strings.Split(token, "_")
		if len(parts) >= 3 {
			userID, _ := strconv.Atoi(parts[1])
			return userID, nil
		}
	}
	return 0, fmt.Errorf("token inválido")
}

func handleGetMe(c *gin.Context) {
	userID := c.GetInt("userID")
	
	// Buscar usuario por ID
	for _, user := range users {
		if user.ID == userID {
			c.JSON(http.StatusOK, User{
				ID:        user.ID,
				Phone:     user.Phone,
				FullName:  user.FullName,
				CreatedAt: user.CreatedAt,
			})
			return
		}
	}
	
	c.JSON(http.StatusNotFound, gin.H{"message": "Usuario no encontrado"})
}

func handleLogout(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Sesión cerrada"})
}

func handleGetBalance(c *gin.Context) {
	userID := c.GetInt("userID")
	
	wallet, exists := wallets[userID]
	if !exists {
		// Crear wallet si no existe
		wallet = Wallet{
			UserID:   userID,
			Balance:  5000,
			Currency: "XAF",
		}
		wallets[userID] = wallet
	}
	
	response := BalanceResponse{
		Balance:  wallet.Balance,
		Currency: wallet.Currency,
	}
	
	c.JSON(http.StatusOK, response)
}

func handleGetTransactions(c *gin.Context) {
	userID := c.GetInt("userID")
	page := 1
	limit := 20
	
	if p := c.Query("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil {
			page = parsed
		}
	}
	
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil {
			limit = parsed
		}
	}
	
	userTxs := transactions[userID]
	total := len(userTxs)
	
	// Paginación
	start := (page - 1) * limit
	end := start + limit
	if end > total {
		end = total
	}
	
	if start >= total {
		userTxs = []Transaction{}
	} else {
		userTxs = userTxs[start:end]
	}
	
	response := TransactionResponse{
		Transactions: userTxs,
		Total:        total,
	}
	
	c.JSON(http.StatusOK, response)
}

func handleDeposit(c *gin.Context) {
	userID := c.GetInt("userID")
	
	var req struct {
		Amount    int    `json:"amount"`
		Method    string `json:"method"`
		Reference string `json:"reference"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Datos inválidos"})
		return
	}
	
	if req.Amount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Importe inválido"})
		return
	}
	
	wallet := wallets[userID]
	newBalance := wallet.Balance + req.Amount
	wallet.Balance = newBalance
	wallets[userID] = wallet
	
	// Crear transacción
	tx := Transaction{
		ID:         nextTxID,
		UserID:     userID,
		Type:       "deposit",
		Amount:     req.Amount,
		Method:     req.Method,
		Reference:  req.Reference,
		Status:     "completed",
		CreatedAt:  time.Now(),
	}
	
	transactions[userID] = append(transactions[userID], tx)
	nextTxID++
	
	c.JSON(http.StatusOK, gin.H{
		"balance":     newBalance,
		"transaction": tx,
	})
}

func handleWithdraw(c *gin.Context) {
	userID := c.GetInt("userID")
	
	var req struct {
		Amount      int    `json:"amount"`
		Method      string `json:"method"`
		Destination string `json:"destination"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Datos inválidos"})
		return
	}
	
	if req.Amount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Importe inválido"})
		return
	}
	
	wallet := wallets[userID]
	if req.Amount > wallet.Balance {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Saldo insuficiente"})
		return
	}
	
	newBalance := wallet.Balance - req.Amount
	wallet.Balance = newBalance
	wallets[userID] = wallet
	
	// Crear transacción
	tx := Transaction{
		ID:         nextTxID,
		UserID:     userID,
		Type:       "withdraw",
		Amount:     req.Amount,
		Method:     req.Method,
		Reference:  req.Destination,
		Status:     "completed",
		CreatedAt:  time.Now(),
	}
	
	transactions[userID] = append(transactions[userID], tx)
	nextTxID++
	
	c.JSON(http.StatusOK, gin.H{
		"balance":     newBalance,
		"transaction": tx,
	})
}

func handleTransfer(c *gin.Context) {
	userID := c.GetInt("userID")
	
	var req struct {
		To      int    `json:"to"`
		Amount  int    `json:"amount"`
		Concept string `json:"concept"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Datos inválidos"})
		return
	}
	
	wallet := wallets[userID]
	if req.Amount > wallet.Balance {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Saldo insuficiente"})
		return
	}
	
	newBalance := wallet.Balance - req.Amount
	wallet.Balance = newBalance
	wallets[userID] = wallet
	
	// Crear transacción
	tx := Transaction{
		ID:         nextTxID,
		UserID:     userID,
		Type:       "transfer_sent",
		Amount:     req.Amount,
		Method:     "EGCHAT",
		Reference:  fmt.Sprintf("A: %d · %s", req.To, req.Concept),
		Status:     "completed",
		CreatedAt:  time.Now(),
	}
	
	transactions[userID] = append(transactions[userID], tx)
	nextTxID++
	
	c.JSON(http.StatusOK, gin.H{
		"balance":     newBalance,
		"transaction": tx,
	})
}

func handleRechargeCode(c *gin.Context) {
	userID := c.GetInt("userID")
	
	var req struct {
		Code string `json:"code"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Datos inválidos"})
		return
	}
	
	if req.Code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Código requerido"})
		return
	}
	
	// Validar formato del código
	cleanCode := strings.Replace(req.Code, "-", "", -1)
	if len(cleanCode) != 16 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Código inválido"})
		return
	}
	
	code, exists := rechargeCodes[req.Code]
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Código no válido"})
		return
	}
	
	if code.Used {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Código ya utilizado"})
		return
	}
	
	// Marcar código como usado
	now := time.Now()
	code.Used = true
	code.UsedBy = &userID
	code.UsedAt = &now
	rechargeCodes[req.Code] = code
	
	// Actualizar wallet
	wallet := wallets[userID]
	newBalance := wallet.Balance + code.Amount
	wallet.Balance = newBalance
	wallets[userID] = wallet
	
	// Crear transacción
	tx := Transaction{
		ID:         nextTxID,
		UserID:     userID,
		Type:       "deposit",
		Amount:     code.Amount,
		Method:     "Código de recarga",
		Reference:  req.Code,
		Status:     "completed",
		CreatedAt:  time.Now(),
	}
	
	transactions[userID] = append(transactions[userID], tx)
	nextTxID++
	
	c.JSON(http.StatusOK, gin.H{
		"balance": newBalance,
		"amount":  code.Amount,
		"message": fmt.Sprintf("%d XAF añadidos", code.Amount),
	})
}

func handleLiaChat(c *gin.Context) {
	userID := c.GetInt("userID")
	
	var req struct {
		Message string `json:"message"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Mensaje requerido"})
		return
	}
	
	wallet := wallets[userID]
	balance := wallet.Balance
	lower := strings.ToLower(req.Message)
	
	var reply string
	
	// Lógica de respuestas de LIA-25
	if strings.Contains(lower, "saldo") || strings.Contains(lower, "balance") {
		reply = fmt.Sprintf("Tu saldo actual es **%d XAF**. ¿Deseas recargar o retirar?", balance)
	} else if strings.Contains(lower, "hola") || strings.Contains(lower, "buenos") {
		reply = "¡Hola! Soy Lia-25, tu asistente inteligente de EGCHAT. ¿En qué puedo ayudarte hoy?"
	} else if strings.Contains(lower, "taxi") {
		reply = "Puedo ayudarte a pedir un taxi. Ve a la sección MiTaxi desde el menú principal."
	} else if strings.Contains(lower, "salud") || strings.Contains(lower, "hospital") {
		reply = "En la sección Salud encontrarás hospitales, farmacias y puedes pedir citas médicas."
	} else if strings.Contains(lower, "supermercado") || strings.Contains(lower, "compra") {
		reply = "Puedes hacer compras en línea desde la sección Supermercados. Tenemos tiendas en Malabo y Bata."
	} else if strings.Contains(lower, "transferir") || strings.Contains(lower, "enviar dinero") {
		reply = "Para enviar dinero, ve a Mi Monedero → Enviar, o dime el número y el importe."
	} else if strings.Contains(lower, "gracias") {
		reply = "¡De nada! Estoy aquí para ayudarte. ¿Hay algo más?"
	} else {
		reply = fmt.Sprintf("Entendido: \"%s\". Puedo ayudarte con saldo, transferencias, taxi, salud, supermercados y más.", req.Message)
	}
	
	// Guardar conversación
	conv := LIAConversation{
		ID:        nextConvID,
		UserID:    userID,
		Message:   req.Message,
		Reply:     reply,
		CreatedAt: time.Now(),
	}
	
	conversations[userID] = append(conversations[userID], conv)
	nextConvID++
	
	response := LIAResponse{
		Reply:     reply,
		Timestamp: time.Now(),
	}
	
	c.JSON(http.StatusOK, response)
}

func handleGetProfile(c *gin.Context) {
	userID := c.GetInt("userID")
	
	// Buscar usuario por ID
	for _, user := range users {
		if user.ID == userID {
			c.JSON(http.StatusOK, user)
			return
		}
	}
	
	c.JSON(http.StatusNotFound, gin.H{"message": "Usuario no encontrado"})
}

func handleUpdateProfile(c *gin.Context) {
	userID := c.GetInt("userID")
	
	var req struct {
		FullName string `json:"full_name"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Datos inválidos"})
		return
	}
	
	// Actualizar usuario
	for phone, user := range users {
		if user.ID == userID {
			user.FullName = req.FullName
			users[phone] = user
			c.JSON(http.StatusOK, User{
				ID:       user.ID,
				Phone:    user.Phone,
				FullName: user.FullName,
				CreatedAt: user.CreatedAt,
			})
			return
		}
	}
	
	c.JSON(http.StatusNotFound, gin.H{"message": "Usuario no encontrado"})
}

func handleChangePassword(c *gin.Context) {
	userID := c.GetInt("userID")
	
	var req struct {
		OldPassword string `json:"oldPassword"`
		NewPassword string `json:"newPassword"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Datos inválidos"})
		return
	}
	
	// Buscar usuario y verificar contraseña actual
	for phone, user := range users {
		if user.ID == userID {
			if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)); err != nil {
				c.JSON(http.StatusUnauthorized, gin.H{"message": "Contraseña actual incorrecta"})
				return
			}
			
			// Generar nuevo hash
			hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
			user.PasswordHash = string(hashedPassword)
			users[phone] = user
			
			c.JSON(http.StatusOK, gin.H{"message": "Contraseña actualizada"})
			return
		}
	}
	
	c.JSON(http.StatusNotFound, gin.H{"message": "Usuario no encontrado"})
}
