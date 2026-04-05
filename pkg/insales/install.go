package insales

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
)

type InstallInstallService struct {
	config *InsalesAppConfig
}
// NewInstallService создает новый сервис установки
func NewInstallService(config *InsalesAppConfig) *InstallInstallService {
	return &InstallInstallService{
		config: config,
	}
}

// GeneratePassword генерирует пароль для магазина
// Формула: password = MD5(token + secret_key)
func (s *InstallInstallService) GeneratePassword(token string) string {
	data := token + s.config.AppSecret
	hash := md5.Sum([]byte(data))
	return hex.EncodeToString(hash[:])
}

// CreateShopData создает данные магазина для сохранения
func (s *InstallInstallService) CreateShopData(installData *InstallQueryParams) *InstallShopData {
	password := s.GeneratePassword(installData.Token)
	
	return &InstallShopData{
		ShopDomain: installData.Shop,
		Password:   password,
		InsalesID:  installData.InsalesId,
	}
}

// ExtractAutoLoginCallbackParams извлекает параметры из URL запроса (для HTTP хендлера)
func (a *InstallInstallService) ExtractInstallParams(queryParams map[string][]string) (*InstallQueryParams, error) {
	params := &InstallQueryParams{}
	
	var ok bool
	if params.Token, ok = a.getQueryParam(queryParams, "token"); !ok {
		return nil, fmt.Errorf("missing token parameter")
	}
	if params.Shop, ok = a.getQueryParam(queryParams, "shop"); !ok {
		return nil, fmt.Errorf("missing shop parameter")
	}
	if params.InsalesId, ok = a.getQueryParam(queryParams, "insales_id"); !ok {
		return nil, fmt.Errorf("missing insales_id parameter")
	}
		
	return params, nil
}

// getQueryParam получает параметр из query строки
func (a *InstallInstallService) getQueryParam(params map[string][]string, key string) (string, bool) {
	if values, ok := params[key]; ok && len(values) > 0 {
		return values[0], true
	}
	return "", false
}