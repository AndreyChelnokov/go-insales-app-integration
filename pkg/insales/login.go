package insales

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"time"
)


type InstallLoginService struct {
	config *InsalesAppConfig
}
// NewInstallService создает новый сервис установки
func NewLoginService(config *InsalesAppConfig) *InstallLoginService {
	return &InstallLoginService{
		config: config,
	}
}

// generateMD5Hash генерирует MD5 хеш
func (a *InstallLoginService) generateMD5Hash(data string) string {
	hash := md5.Sum([]byte(data))
	return hex.EncodeToString(hash[:])
}

// generateRandomToken генерирует случайный токен
func (a *InstallLoginService) generateRandomToken() string {
	// Простая генерация, в реальном проекте используйте crypto/rand
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

func (a *InstallLoginService) generateOneTimeToken(email, insalesId, userId string) string {
	// Простая генерация, в реальном проекте используйте crypto/rand
	return a.generateMD5Hash(email + insalesId + userId)
}


// GenerateAutoLoginURL генерирует URL для автологина пользователя
func (a *InstallLoginService) GenerateAutoLoginURL(params *LoginParams, path string) (*AutoLoginResponse, error) {
	if params.UserEmail == "" {
		return nil, fmt.Errorf("user email is required")
	}
	if params.InsalesId == "" {
		return nil, fmt.Errorf("insales id is required")
	}
	if params.UserID == "" {
		return nil, fmt.Errorf("user id is required")
	}
	if params.Shop == "" {
		return nil, fmt.Errorf("shop domain is required")
	}
	if a.config.AppSecret == "" {
		return nil, fmt.Errorf("app secret is required")
	}	
	
	// Формируем данные для token
	oneTimeToken := a.generateOneTimeToken(params.UserEmail, params.InsalesId, params.UserID)

	callbackUrl := fmt.Sprintf(
		"https://%s/%s?insales_id=%s",
		a.config.Domain,
		path,
		params.InsalesId,
	)
	
	// Строим URL для редиректа
	// Формат: https://{shop}/admin/applications/{app_key}/login?token={token}&login={redirect_url}&token3={token3}
	redirectURL := fmt.Sprintf("https://%s/admin/applications/%s/login?token=%s&login=%s", 
		params.Shop, a.config.AppKey, oneTimeToken, callbackUrl)
	
	return &AutoLoginResponse{
		URL:       redirectURL,
		Token:     oneTimeToken,
		ExpiresAt: time.Now().Add(10 * time.Minute), // Токен действителен 10 минут
	}, nil
}

// VerifyAutoLogin верифицирует данные при возврате из InSales
func (a *InstallLoginService) VerifyAutoLogin(params *AutoLoginVerifyParams) (bool, error) {
	if params.Token3 == "" {
		return false, fmt.Errorf("token3 is required")
	}
	if params.UserEmail == "" {
		return false, fmt.Errorf("user email is required")
	}
	if params.UserName == "" {
		return false, fmt.Errorf("user name is required")
	}
	if params.EmailConfirmed == "" {
		return false, fmt.Errorf("email confirmed is required")
	}
	if params.UserID == "" {
		return false, fmt.Errorf("user id is required")
	}

	oneTimeToken := a.generateOneTimeToken(params.UserEmail, params.InsalesId, params.UserID)

	if params.UserApiPassword == "" {
		return false, fmt.Errorf("user api password is required")
	}

	genTokenParam := &AutoLoginGenerateTokenParam{
		Token: oneTimeToken,
		UserEmail: params.UserEmail,
		UserName: params.UserName,
		UserID: params.UserID,
		EmailConfirmed: params.EmailConfirmed,
		InsalesId: params.InsalesId,
		UserApiPassword: params.UserApiPassword,
	}

	// Генерируем ожидаемый token3
	expectedToken3 := a.GenerateToken3(genTokenParam)
	
	// Сравниваем с полученным
	return expectedToken3 == params.Token3, nil
}

// Генерация token3 по алгоритму от insales для проверки подленности запроса
func (a *InstallLoginService) GenerateToken3(param *AutoLoginGenerateTokenParam) string {
	// Склеиваем строку в правильном порядке
	data := param.Token + param.UserEmail + param.UserName + param.UserID + param.EmailConfirmed + param.UserApiPassword
	
	// Вычисляем MD5 хеш
	hash := md5.Sum([]byte(data))
	
	// Конвертируем в hex строку
	token3 := hex.EncodeToString(hash[:])
	
	return token3
}
	
// ExtractLoginCallbackParams извлекает параметры из URL запроса (для HTTP хендлера)
func (a *InstallLoginService) ExtractLoginCallbackParams(queryParams map[string][]string) (*LoginCallbackParams, error) {
	params := &LoginCallbackParams{}
	
	var ok bool
	if params.Token, ok = a.getQueryParam(queryParams, "token"); !ok {
		return nil, fmt.Errorf("missing token parameter")
	}
	if params.Token3, ok = a.getQueryParam(queryParams, "token3"); !ok {
		return nil, fmt.Errorf("missing token3 parameter")
	}
	if params.UserID, ok = a.getQueryParam(queryParams, "user_id"); !ok {
		return nil, fmt.Errorf("missing user_id parameter")
	}
	if params.UserEmail, ok = a.getQueryParam(queryParams, "user_email"); !ok {
		return nil, fmt.Errorf("missing user_email parameter")
	}
	if params.UserName, ok = a.getQueryParam(queryParams, "user_name"); !ok {
		return nil, fmt.Errorf("missing user_name parameter")
	}
	if params.EmailConfirmed, ok = a.getQueryParam(queryParams, "email_confirmed"); !ok {
		return nil, fmt.Errorf("missing email_confirmed parameter")
	}

	if params.InsalesId, ok = a.getQueryParam(queryParams, "insales_id"); !ok {
		return nil, fmt.Errorf("missing insales_id parameter")
	}

	
		
	return params, nil
}

func (a *InstallLoginService) ExtractLoginParams(queryParams map[string][]string) (*LoginParams, error) {
	params := &LoginParams{}
	
	var ok bool

	if params.UserID, ok = a.getQueryParam(queryParams, "user_id"); !ok {
		return nil, fmt.Errorf("missing user_id parameter")
	}
	if params.UserEmail, ok = a.getQueryParam(queryParams, "user_email"); !ok {
		return nil, fmt.Errorf("missing user_email parameter")
	}
	if params.InsalesId, ok = a.getQueryParam(queryParams, "insales_id"); !ok {
		return nil, fmt.Errorf("missing user_name parameter")
	}
	if params.Shop, ok = a.getQueryParam(queryParams, "shop"); !ok {
		return nil, fmt.Errorf("missing email_confirmed parameter")
	}

		
	return params, nil
}

// getQueryParam получает параметр из query строки
func (a *InstallLoginService) getQueryParam(params map[string][]string, key string) (string, bool) {
	if values, ok := params[key]; ok && len(values) > 0 {
		return values[0], true
	}
	return "", false
}

// getQueryParamOrDefault получает параметр или возвращает значение по умолчанию
func (a *InstallLoginService) getQueryParamOrDefault(params map[string][]string, key, defaultValue string) string {
	if values, ok := params[key]; ok && len(values) > 0 {
		return values[0]
	}
	return defaultValue
}

// GenerateShopPassword генерирует пароль для магазина (вспомогательная функция)
func (a *InstallLoginService) GenerateShopPassword(shopDomain, token string) string {
	// В реальном приложении формула: MD5(token + app_secret)
	return a.generateMD5Hash(token + a.config.AppSecret)
}