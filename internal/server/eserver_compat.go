package server

import "strings"

// eserverPrefixAliases maps the modular document roots of the EServer PHP
// edition onto the compatibility paths implemented by the Go handlers.  The
// Go routes were originally named after the old Chinese module folders; the
// EServer UI uses these lowercase directory names instead.
var eserverPrefixAliases = []struct{ from, to string }{
	{"/admin-panel/api/", "/管理员/api/"},
	{"/doctor-management/api/", "/医生管理系统/api/"},
	{"/doctor-messages/api/", "/医生查看留言/api/"},
	{"/patient-messages/api/", "/患者留言/api/"},
	{"/patient-profile/api/", "/患者个人信息/api/"},
	{"/injection-activity/api/", "/患者注射与活性动态/api/"},
	{"/hemophilia-ai/api/", "/血友病专用AI/api/"},
}

// eserverNameAliases covers the two renamed DICOM endpoints in the EServer
// frontend.  The handlers are otherwise shared, so the alias only changes
// the request path seen by the mux.
var eserverNameAliases = map[string]string{
	"/api/dicom_download.php": "/api/dicom-download.php",
	"/api/dicom_preview.php":  "/api/dicom-preview.php",
}

// eserverPathAlias converts an EServer-edition API URL into the equivalent
// Go route. It returns ("", false) when the path is not one of the aliases;
// the caller should then serve the request unchanged.
func eserverPathAlias(path string) (string, bool) {
	if alias, ok := eserverNameAliases[path]; ok {
		return alias, true
	}
	for _, pair := range eserverPrefixAliases {
		if strings.HasPrefix(path, pair.from) {
			return pair.to + strings.TrimPrefix(path, pair.from), true
		}
	}
	return "", false
}
