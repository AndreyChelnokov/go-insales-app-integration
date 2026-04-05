package insales

// AutoLogin сервис для работы с автологином InSales
type InsalesApp struct {
	config *InsalesAppConfig
}

// NewInsalesApp создает новый экземпляр сервиса автологина
func NewInsalesApp(config *InsalesAppConfig) *InsalesApp {
	return &InsalesApp{
		config: config,
	}
}