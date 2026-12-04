package services

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"testing"

	"github.com/PL290723/URBIA/backend-go/internal/auth"
	"github.com/PL290723/URBIA/backend-go/internal/dominio"
	"github.com/PL290723/URBIA/backend-go/internal/response"
)

func TestErrorApoyo(t *testing.T) {
	casos := map[dominio.MotivoApoyo]int{
		dominio.ApoyoRolNoValido: http.StatusForbidden,
		dominio.ApoyoPropio:      http.StatusForbidden,
		dominio.ApoyoCerrado:     http.StatusConflict,
	}
	for motivo, status := range casos {
		var appErr *response.AppError
		if err := errorApoyo(motivo); !errors.As(err, &appErr) || appErr.Status != status {
			t.Errorf("%q: se esperaba %d, llegó %v", motivo, status, err)
		}
	}
	if err := errorApoyo(dominio.ApoyoPermitido); err != nil {
		t.Errorf("un apoyo permitido no es error: %v", err)
	}
}

func TestApoyarSoloCiudadano(t *testing.T) {
	// El administrador se rechaza antes de tocar la base (repo nil).
	s := NewApoyoService(nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	_, err := s.Apoyar(context.Background(), auth.Sesion{UsuarioID: 1, Rol: dominio.RolAdministrador}, 5)
	var appErr *response.AppError
	if !errors.As(err, &appErr) || appErr.Status != http.StatusForbidden {
		t.Fatalf("se esperaba 403, llegó %v", err)
	}
}
