package user

import (
	appUserSrv "github.com/seternate/go-lanty/internal/application/user"
	domainuser "github.com/seternate/go-lanty/internal/domain/user"
	apimodel "github.com/seternate/go-lanty/pkg/api/models/user"
)

func NewUser(userView *appUserSrv.UserView) *apimodel.User {
	return &apimodel.User{
		IP:   userView.IPv4Address,
		Name: userView.Username,
	}
}

func NewUserFromDomain(user *domainuser.User) *apimodel.User {
	return &apimodel.User{
		IP:   user.IPv4Address.String(),
		Name: user.Username,
	}
}

func ToCommand(req *apimodel.UpsertUserRequest, ipv4Address string) appUserSrv.UpsertUserCommand {
	return appUserSrv.UpsertUserCommand{
		IPv4Address: ipv4Address,
		Username:    req.Name,
	}
}
