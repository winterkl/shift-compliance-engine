package oauth_api

import (
	"context"

	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
)

type iEmployeeGetter interface {
	GetByLogin(ctx context.Context, login string) (employee_entity.Employee, error)
}

type OAuthAPI struct {
	host           string
	clientID       string
	clientSecret   string
	scopes         []string
	employeeGetter iEmployeeGetter
}

func New(host, clientID, clientSecret string, scopes []string, employeeGetter iEmployeeGetter) *OAuthAPI {
	return &OAuthAPI{
		host:           host,
		clientID:       clientID,
		clientSecret:   clientSecret,
		scopes:         scopes,
		employeeGetter: employeeGetter,
	}
}

func (a *OAuthAPI) GetMasterToken(_ context.Context) (string, error) {
	return "local-master-token", nil
}

func (a *OAuthAPI) ValidateUserToken(_ context.Context, userToken string) (bool, error) {
	return userToken != "", nil
}

func (a *OAuthAPI) GetUserTokenData(_ context.Context, userToken string) (map[string]interface{}, error) {
	return map[string]interface{}{
		"login": userToken,
	}, nil
}

func (a *OAuthAPI) GetUserIdentity(ctx context.Context, login string) (domain.UserIdentity, error) {
	emp, err := a.employeeGetter.GetByLogin(ctx, login)
	if err != nil {
		return domain.UserIdentity{}, err
	}
	return domain.UserIdentity{
		ID:         emp.ID,
		Login:      emp.Login,
		FIO:        emp.Fio,
		RoleID:     emp.RoleID,
		LocationID: emp.LocationID,
	}, nil
}
