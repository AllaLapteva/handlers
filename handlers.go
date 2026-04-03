package handlers

import (
	"embed"
	"encoding/json"
	"html/template"
	"net/http"

	"github.com/AllaLapteva/qr"
)

//go:embed index.html
var fs embed.FS

// Структура для отправки ответа в виде json
type ResultData struct {
	Success bool   `json:"success"`
	QRCode  string `json:"qrcode,omitempty"`
	Error   string `json:"error,omitempty"`
}

// Структура для вывода ответа на web-страницу
type PageData struct {
	User   qr.UserData
	Result ResultData
}

// Обрабатывет запрос, введенный на странице index.html. Страница содержит поля для ввода информации о сотруднике (ФИО, должность, телефон).
// На основе введенных данных формируется визитка сотрудника в виде qrcode и выводится на ту же страницу.
func WebFormHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFS(fs, "index.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if r.Method == http.MethodPost {
		// Получаем данные
		data := qr.UserData{}

		data.FirstName = r.FormValue("firstname")
		data.LastName = r.FormValue("lastname")
		data.MiddleName = r.FormValue("middlename")
		data.Company = r.FormValue("company")
		data.Position = r.FormValue("position")
		data.Phone = r.FormValue("phone")

		// Формируем строку для визитки
		result := ResultData{}

		img, err := data.GenerateQRCode()
		if err != nil {
			result.Error = err.Error()
		} else {
			result.QRCode = img
		}

		page := PageData{User: data, Result: result}

		tmpl.Execute(w, page)

		return
	}

	tmpl.Execute(w, nil)

}

// Обрабатывает запрос, полученный в виде JSON. JSON должен содержать поля, удовлетворяющие структуре UserData.
// На основе полученных данных формируется визитка сотрудника в виде qrcode.
// Ответ возвращается в виде JSON, основанный на структуре ResultData
func GetQRCodeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {

		defer r.Body.Close()

		// Декодируем JSON из тела запроса
		var user qr.UserData
		err := json.NewDecoder(r.Body).Decode(&user)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Формирование QR-кода
		var res ResultData
		qr, err := user.GenerateQRCode()
		if err != nil {
			res.Success = false
			res.Error = err.Error()
		} else {
			res.Success = true
			res.QRCode = qr
		}

		// Отправляем ответ
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(res)
	}
}

// Определяет все реализованные API методы
func InitHandlers() {
	http.HandleFunc("/", WebFormHandler)
	http.HandleFunc("/api/GetQRCode", GetQRCodeHandler)
}
