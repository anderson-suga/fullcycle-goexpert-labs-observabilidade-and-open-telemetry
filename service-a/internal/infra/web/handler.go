package web

import (
	"encoding/json"
	"net/http"

	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-a/internal/dto"
	"github.com/anderson-suga/fullcycle-goexpert-labs-observabilidade-and-open-telemetry/service-a/internal/usecase"
)

type WebHandler struct {
	UseCase *usecase.ProcessZipcodeUseCase
}

// NewWebHandler creates a new WebHandler.
func NewWebHandler(uc *usecase.ProcessZipcodeUseCase) *WebHandler {
	return &WebHandler{UseCase: uc}
}

func (h *WebHandler) Handle(w http.ResponseWriter, r *http.Request) {
    var input dto.InputDTO

    // decode JSON input
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        w.WriteHeader(http.StatusBadRequest)
        return
    }

    // execute use case
	response, statusCode, err := h.UseCase.Execute(r.Context(), input.Cep)

    // write response
	w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(statusCode)

	if err != nil {
        // handle specific status codes
        if statusCode == 422 {
            json.NewEncoder(w).Encode(dto.ErrorResponse{Message: "invalid zipcode"})
            return
        }

        // for other errors, return generic message
        w.Write([]byte(response)) 
        return
    }

	w.Write([]byte(response))
}