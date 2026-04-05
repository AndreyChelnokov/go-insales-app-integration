package insales

import "time"

// InsalesAppConfig конфигурация для приложения InSales
type InsalesAppConfig struct {
	AppSecret string // Секретный ключ приложения из InSales
	AppKey    string // Ключ приложения
	Domain	  string // Домен вашего приложения (для обратного вызова)
}

// AutoLoginParams параметры для генерации автологина
type LoginParams struct {
	UserEmail 		string // Email пользователя
	InsalesId  		string // ID пользователя в InSales
	UserID    		string // ID пользователя в вашей системе
	Shop      		string // Домен магазина (example.myinsales.ru)
}

type LoginCallbackParams struct {
	Token   string            // Токен из запроса
	Token3  string            // token3 из запроса
	UserID  string            // user_id из запроса
	UserEmail string          // user_email из запроса
	UserName   string          // user_name из запроса
	EmailConfirmed   string          // email_confirmed из запроса
	InsalesId string          // Insales ID
}

// AutoLoginResponse ответ с данными для автологина
type AutoLoginResponse struct {
	URL       string    // URL для редиректа
	Token     string    // Сгенерированный токен
	ExpiresAt time.Time // Время истечения токена
}

// AutoLoginVerifyParams параметры для верификации возврата
type AutoLoginVerifyParams struct {
	Token3  string            // token3 из запроса
	UserID  string            // user_id из запроса
	UserEmail string          // user_email из запроса
	UserName   string          // user_name из запроса
	EmailConfirmed   string          // email_confirmed из запроса
	InsalesId string          // Insales ID
	UserApiPassword string		  // Пароль для API, который нужно получить из БД по InsalesId
}

type AutoLoginGenerateTokenParam struct {
	Token  string            // token
	UserID  string            // user_id из запроса
	UserEmail string          // user_email из запроса
	UserName   string          // user_name из запроса
	EmailConfirmed   string          // email_confirmed из запроса
	InsalesId string          // Insales ID
	UserApiPassword string		  // Пароль для API, который нужно получить из БД по InsalesId
}





// AutoLoginVerifyParams параметры для верификации возврата
type InstallQueryParams struct {
	Token   string            // Токен из запроса
	Shop  string            // Магазин
	InsalesId  string            // Insales ID из запроса
}

type InstallShopData struct {
	ShopDomain string // Домен магазина
	Password   string // Сгенерированный пароль для API
	InsalesID  string // Внутренний ID магазина
}