package server

import "testing"

func TestEServerPathAlias(t *testing.T) {
	cases := map[string]string{
		"/patient-messages/api/patient_login.php":           "/患者留言/api/patient_login.php",
		"/patient-profile/api/get_patient_info.php":         "/患者个人信息/api/get_patient_info.php",
		"/doctor-messages/api/get_messages.php":             "/医生查看留言/api/get_messages.php",
		"/doctor-management/api/records.php":                "/医生管理系统/api/records.php",
		"/admin-panel/api/admin.php":                        "/管理员/api/admin.php",
		"/injection-activity/api/get_injection_records.php": "/患者注射与活性动态/api/get_injection_records.php",
		"/hemophilia-ai/api/send_ai_message.php":            "/血友病专用AI/api/send_ai_message.php",
		"/api/dicom_download.php":                           "/api/dicom-download.php",
		"/api/dicom_preview.php":                            "/api/dicom-preview.php",
	}
	for input, want := range cases {
		got, ok := eserverPathAlias(input)
		if !ok || got != want {
			t.Fatalf("eserverPathAlias(%q) = %q, %v; want %q, true", input, got, ok, want)
		}
	}
	for _, input := range []string{"/api/patient_login.php", "/unrelated/path"} {
		if got, ok := eserverPathAlias(input); ok || got != "" {
			t.Fatalf("eserverPathAlias(%q) = %q, %v; want no alias", input, got, ok)
		}
	}
}
