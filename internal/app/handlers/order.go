package handlers

import (
	"errors"
	"fmt"
	"html/template"
	"net/http"

	chimw "github.com/go-chi/chi/v5/middleware"

	"github.com/webkimru/go-arvision/internal/app/models"
	"github.com/webkimru/go-arvision/internal/service"
)

// OrderHTML renders the inquiry form (/order).
func (h *Handlers) OrderHTML(w http.ResponseWriter, _ *http.Request) {
	h.render(w, http.StatusOK, "order.jet", models.HTMLTemplateData{
		Title:       "Задать вопрос — Алексей Якимчук | ARVision",
		Description: "Форма обратной связи: задать вопрос по веб-разработке, сопровождению сайтов и e-commerce проектам.",
		Canonical:   "https://arvision.ru/order/",
		Robots:      "noindex, follow",
	})

}

// OrderPost handles submission of the inquiry form (POST /order).
func (h *Handlers) OrderPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		h.render(w, http.StatusBadRequest, "order.jet", models.HTMLTemplateData{
			Title: "Задать вопрос — ARvision",
			Error: "Некорректные данные формы. Попробуйте ещё раз.",
		})
		return
	}

	input := models.OrderInput{
		Topic:   r.FormValue("topic"),
		Name:    r.FormValue("name"),
		Phone:   r.FormValue("phone"),
		Email:   r.FormValue("email"),
		Message: r.FormValue("order"),
		IP:      chimw.GetClientIP(r.Context()),
	}

	if err := h.service.SubmitOrder(r.Context(), input); err != nil {
		if errors.Is(err, service.ErrValidation) {
			h.render(w, http.StatusUnprocessableEntity, "order.jet", models.HTMLTemplateData{
				Title: "Задать вопрос — ARvision",
				Error: "Пожалуйста, укажите ваше имя и номер телефона.",
				Data:  input,
			})
			return
		}

		h.log.Errorf("handlers - OrderPost - SubmitOrder: %v", err)
		h.render(w, http.StatusInternalServerError, "order.jet", models.HTMLTemplateData{
			Title: "Задать вопрос — ARvision",
			Error: "Не удалось отправить сообщение. Позвоните по телефону или напишите на почту.",
			Data:  input,
		})
		return
	}

	h.log.Infow("New inquiry received", "name", input.Name, "phone", input.Phone, "ip", input.IP)

	h.render(w, http.StatusOK, "order.jet", models.HTMLTemplateData{
		Title:   "Задать вопрос — ARvision",
		Success: "Спасибо за обращение! Сообщение принято. Я свяжусь с вами в ближайшее время.",
	})
}

// OrderAJAXPost handles AJAX inquiry submissions from static/js/common.js (POST /order with X-Requested-With).
func (h *Handlers) OrderAJAXPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		h.writeOrderAJAX(w, false, "Некорректные данные формы. Попробуйте ещё раз.")
		return
	}

	input := models.OrderInput{
		Topic:   r.FormValue("topic"),
		Name:    r.FormValue("name"),
		Phone:   r.FormValue("phone"),
		Email:   r.FormValue("email"),
		Message: r.FormValue("order"),
		IP:      chimw.GetClientIP(r.Context()),
	}

	if err := h.service.SubmitOrder(r.Context(), input); err != nil {
		if errors.Is(err, service.ErrValidation) {
			h.writeOrderAJAX(w, false, "Пожалуйста, укажите ваше имя и номер телефона.")
			return
		}

		h.log.Errorf("handlers - OrderAJAXPost - SubmitOrder: %v", err)
		h.writeOrderAJAX(w, false, "Не удалось отправить сообщение. Позвоните по телефону или напишите на почту.")
		return
	}

	h.log.Infow("New inquiry received (AJAX)", "name", input.Name, "phone", input.Phone, "ip", input.IP)
	h.writeOrderAJAX(w, true, "Спасибо за обращение! Сообщение принято. Я свяжусь с вами в ближайшее время.")
}

func (h *Handlers) writeOrderAJAX(w http.ResponseWriter, ok bool, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if ok {
		_, _ = fmt.Fprintf(w, `<p>%s</p><script>var statSend = true;</script>`, template.HTMLEscapeString(message))
		return
	}
	_, _ = fmt.Fprintf(w, `<p style="color:#ff8a8a;">%s</p><script>var statSend = false;</script>`, template.HTMLEscapeString(message))
}
