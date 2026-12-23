package messages

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

// searchPatients implements the EServer doctor dashboard patient search.
// The response mirrors the EServer PHP contract:
// {"success":true,"data":{"patients":[{id,name,phone,age,province,city}]}}
func (h *handler) searchPatients(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMethodError(w, http.MethodGet)
		return
	}
	principal, err := h.authenticate(r, roleDoctor)
	if err != nil {
		h.writeAuthError(w, err)
		return
	}
	if h.db == nil {
		writeResponse(w, http.StatusInternalServerError, false, "数据库未配置", nil)
		return
	}
	if err := h.requireActiveDoctor(principal.UserID); err != nil {
		h.writeDoctorStatusError(w, err, "查询失败，请稍后重试")
		return
	}
	keyword := strings.TrimSpace(r.URL.Query().Get("keyword"))
	limit := 10
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if n, convErr := strconv.Atoi(raw); convErr == nil {
			limit = n
		}
	}
	if limit < 1 || limit > 50 {
		limit = 10
	}
	patients := make([]map[string]any, 0)
	if keyword != "" {
		like := "%" + keyword + "%"
		rows, queryErr := h.db.Query(`SELECT id, name, phone, age, province, city
            FROM patients WHERE name LIKE ? OR phone LIKE ? ORDER BY id DESC LIMIT ?`,
			like, like, limit)
		if queryErr != nil {
			writeResponse(w, http.StatusInternalServerError, false, "查询失败，请稍后重试", nil)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var id, name, phone, province, city string
			var age int
			if scanErr := rows.Scan(&id, &name, &phone, &age, &province, &city); scanErr != nil {
				writeResponse(w, http.StatusInternalServerError, false, "查询失败，请稍后重试", nil)
				return
			}
			patients = append(patients, map[string]any{
				"id": id, "name": name, "phone": phone, "age": age,
				"province": province, "city": city,
			})
		}
		if rowsErr := rows.Err(); rowsErr != nil {
			writeResponse(w, http.StatusInternalServerError, false, "查询失败，请稍后重试", nil)
			return
		}
	}
	writeResponse(w, http.StatusOK, true, "查询成功", map[string]any{"patients": patients})
}

// sendDoctorMessage implements the EServer doctor dashboard's proactive
// message action.  It inserts a replied patient_messages row plus its
// doctor_replies reply in one transaction, matching the PHP implementation.
func (h *handler) sendDoctorMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeMethodError(w, http.MethodPost)
		return
	}
	principal, err := h.authenticate(r, roleDoctor)
	if err != nil {
		h.writeAuthError(w, err)
		return
	}
	if h.db == nil {
		writeResponse(w, http.StatusInternalServerError, false, "数据库未配置", nil)
		return
	}
	body, err := decodeObject(r)
	if err != nil {
		writeResponse(w, http.StatusBadRequest, false, "请求数据格式不正确", nil)
		return
	}
	content := strings.TrimSpace(stringFieldValue(body["content"]))
	if content == "" {
		writeResponse(w, http.StatusBadRequest, false, "留言内容不能为空", nil)
		return
	}
	if len([]rune(content)) > 2000 {
		writeResponse(w, http.StatusBadRequest, false, "留言内容过长，请控制在2000字以内", nil)
		return
	}
	if raw, exists := body["doctor_id"]; exists {
		if supplied, oerr := integerRaw(raw); oerr == nil && supplied != principal.UserID {
			writeResponse(w, http.StatusForbidden, false, "无权以其他医生身份发送留言", nil)
			return
		}
	}
	patientID, hasPatientID, parseErr := optionalID(body, "patient_id")
	if parseErr != nil || !hasPatientID {
		writeResponse(w, http.StatusBadRequest, false, "患者ID不能为空", nil)
		return
	}

	var department string
	var doctorID int64
	if err := h.db.QueryRow(`SELECT id, department FROM doctors WHERE id = ? AND status = 1 LIMIT 1`,
		principal.UserID).Scan(&doctorID, &department); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeResponse(w, http.StatusForbidden, false, "医生账号不存在或已停用", nil)
			return
		}
		writeResponse(w, http.StatusInternalServerError, false, "发送失败，请稍后重试", nil)
		return
	}
	if strings.TrimSpace(department) == "" {
		department = "血液内科"
	}

	var patientName, phone, province, city string
	var age int
	var inhibitor int
	if err := h.db.QueryRow(`SELECT name, phone, age, province, city, inhibitor FROM patients WHERE id = ? LIMIT 1`,
		patientID).Scan(&patientName, &phone, &age, &province, &city, &inhibitor); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeResponse(w, http.StatusNotFound, false, "患者不存在", nil)
			return
		}
		writeResponse(w, http.StatusInternalServerError, false, "发送失败，请稍后重试", nil)
		return
	}
	antibody := "no"
	if inhibitor == 1 {
		antibody = "yes"
	}

	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeResponse(w, http.StatusInternalServerError, false, "发送失败，请稍后重试", nil)
		return
	}
	result, err := tx.Exec(`INSERT INTO patient_messages
        (patient_id, patient_name, phone, age, province, city, antibody, department,
         content, images, status, created_at, updated_at)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, 'replied', NOW(), NOW())`,
		strconv.FormatInt(patientID, 10), patientName, phone, age, province, city, antibody, department, content)
	if err != nil {
		_ = tx.Rollback()
		writeResponse(w, http.StatusInternalServerError, false, "发送失败，请稍后重试", nil)
		return
	}
	messageID, err := result.LastInsertId()
	if err != nil {
		_ = tx.Rollback()
		writeResponse(w, http.StatusInternalServerError, false, "发送失败，请稍后重试", nil)
		return
	}
	if _, err := tx.Exec(`INSERT INTO doctor_replies (message_id, doctor_id, reply_content, created_at)
        VALUES (?, ?, ?, NOW())`, messageID, strconv.FormatInt(doctorID, 10), content); err != nil {
		_ = tx.Rollback()
		writeResponse(w, http.StatusInternalServerError, false, "发送失败，请稍后重试", nil)
		return
	}
	if err := tx.Commit(); err != nil {
		writeResponse(w, http.StatusInternalServerError, false, "发送失败，请稍后重试", nil)
		return
	}
	writeResponse(w, http.StatusOK, true, "发送成功", map[string]any{"message_id": messageID})
}

func stringFieldValue(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var value string
	if json.Unmarshal(raw, &value) == nil {
		return value
	}
	return ""
}
