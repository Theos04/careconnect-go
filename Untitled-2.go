func setupRoutes(app *fiber.App) {

	api := app.Group("/api")

	// Auth
	api.Post("/login", loginHandler)
	api.Post("/register", registerHandler)

	// Marketplace
	api.Get("/marketplace/products", getProducts)

	// Pharma
	api.Get("/pharma/search", pharmaSearch)

	// Prescriptions
	api.Get("/prescriptions", getPrescriptions)
	api.Post("/prescriptions", createPrescription)

	// Lab Orders
	api.Get("/lab-orders", getLabOrders)

	// Messaging
	api.Get("/conversations", getConversations)

	// Appointments
	api.Get("/appointments", getAppointments)
	

}