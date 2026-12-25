package auth

import (
	"context"
	"reflect"

	"github.com/go-kratos/kratos/v2/transport"
	"github.com/go-kratos/kratos/v2/transport/http"

	"github.com/tx7do/go-utils/trans"
	authzEngine "github.com/tx7do/kratos-authz/engine"
	authz "github.com/tx7do/kratos-authz/middleware"

	authenticationV1 "go-wind-ledger/api/gen/go/authentication/service/v1"
)

func processAuthz(
	ctx context.Context,
	tr transport.Transporter,
	tokenPayload *authenticationV1.UserTokenPayload,
) (context.Context, error) {
	path := authzEngine.Resource(tr.Operation())
	action := defaultAction

	var htr *http.Transport
	var ok bool
	if htr, ok = tr.(*http.Transport); ok {
		path = authzEngine.Resource(htr.PathTemplate())
		action = authzEngine.Action(htr.Request().Method)
	}

	//log.Infof("Coming API Request: PATH[%s] ACTION[%s] USER ROLES[%v] USER ID[%d]",
	//	path, action, tokenPayload.GetRoles(), tokenPayload.UserId,
	//)

	authzClaims := authzEngine.AuthClaims{
		Subjects: trans.Ptr(tokenPayload.GetRoles()),
		Action:   trans.Ptr(action),
		Resource: trans.Ptr(path),
	}

	ctx = authz.NewContext(ctx, &authzClaims)

	return ctx, nil
}

func setRequestOperationId(req interface{}, payload *authenticationV1.UserTokenPayload) error {
	if req == nil || payload == nil {
		return ErrInvalidRequest
	}

	rv := reflect.ValueOf(req)
	if rv.Kind() != reflect.Ptr || rv.IsNil() {
		return ErrInvalidRequest
	}
	v := rv.Elem()
	if v.Kind() != reflect.Struct {
		return nil
	}
	field := v.FieldByName("OperatorId")
	if field.IsValid() && field.CanSet() && field.Kind() == reflect.Ptr {
		val := reflect.ValueOf(&payload.UserId)
		if val.Type().AssignableTo(field.Type()) {
			field.Set(val)
		}
	}

	return nil
}

func setRequestTenantId(req interface{}, payload *authenticationV1.UserTokenPayload) error {
	if req == nil || payload == nil {
		return ErrInvalidRequest
	}

	rv := reflect.ValueOf(req)
	if rv.Kind() != reflect.Ptr || rv.IsNil() {
		return ErrInvalidRequest
	}
	v := rv.Elem()
	if v.Kind() != reflect.Struct {
		return nil
	}
	field := v.FieldByName("TenantId")
	if field.IsValid() && field.CanSet() && field.Kind() == reflect.Ptr {
		if payload.TenantId != nil {
			tenantID := *payload.TenantId
			val := reflect.ValueOf(&tenantID)
			if val.Type().AssignableTo(field.Type()) {
				field.Set(val)
			}
		}
	}

	return nil
}
