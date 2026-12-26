package ui

import (
	"bytes"
	"encoding/json"
	"html/template"
	"io/fs"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
)

const (
	currentCatalogMessages    = 118
	historicalCatalogMessages = 113
	historicalEnglishUI       = "a5af198a9eeae959486a4cb4d270cf0223fafb9835b9688091e36d6cf45e2fff"
)

func historicalEnglishCatalogBytes(t *testing.T) []byte {
	t.Helper()
	b, err := sourcestorage.ReadHistory("../../..", contentidentity.Reference{
		Path: sourcestorage.HistoryRoot + historicalEnglishUI, SHA256: historicalEnglishUI,
	})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// Historical label assertions use the exact archived English key set.
// The production loader continues to require the current English inventory.
func loadHistoricalCatalog(t *testing.T, locale string) (Catalog, error) {
	t.Helper()
	files := fstest.MapFS{"en.json": {Data: historicalEnglishCatalogBytes(t)}}
	if locale != "en" {
		target, err := catalogFiles.ReadFile(locale + ".json")
		if err != nil {
			return Catalog{}, err
		}
		if current, err := Load(locale); err == nil {
			// An upgraded catalog may have more keys. The historical label
			// checks exercise only the old inventory after full validation.
			prior, err := LoadFromFS("en", files)
			if err != nil {
				return Catalog{}, err
			}
			for key := range current.Messages {
				if _, existed := prior.Messages[key]; !existed {
					delete(current.Messages, key)
				}
			}
			target, err = json.Marshal(current)
			if err != nil {
				return Catalog{}, err
			}
		}
		files[locale+".json"] = &fstest.MapFile{Data: target}
	}
	return LoadFromFS(locale, files)
}

func TestLoadEmbeddedCatalogs(t *testing.T) {
	entries, err := fs.ReadDir(catalogFiles, ".")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 66 {
		t.Fatalf("embedded UI inventory = %d, want 66", len(entries))
	}
	missing := "missing keys: execution.exited_with_status, execution.timed_out, image.equivalent_binary_trees, navigation.next_page, navigation.previous_page"
	for _, entry := range entries {
		locale := strings.TrimSuffix(entry.Name(), ".json")
		t.Run(locale, func(t *testing.T) {
			current, err := Load(locale)
			if err == nil {
				if len(current.Messages) != currentCatalogMessages {
					t.Fatalf("current locale %s: messages=%d, error=%v", locale, len(current.Messages), err)
				}
				return
			}
			if locale == "en" || locale == "zh-CN" || !strings.Contains(err.Error(), missing) {
				t.Fatalf("current loader must reject the exact missing-key set: %v", err)
			}
			prior, err := loadHistoricalCatalog(t, locale)
			if err != nil || len(prior.Messages) != historicalCatalogMessages {
				t.Fatalf("historical locale %s: messages=%d, error=%v", locale, len(prior.Messages), err)
			}
		})
	}
}

func TestHeaderAboutProjectMessages(t *testing.T) {
	wants := map[string]string{
		"de-DE": "Über dieses Projekt",
		"en":    "About this project",
		"es-ES": "Acerca de este proyecto",
		"fr-FR": "À propos de ce projet",
		"id-ID": "Tentang proyek ini",
		"it-IT": "Informazioni sul progetto",
		"ja-JP": "このプロジェクトについて",
		"ko-KR": "이 프로젝트 소개",
		"nl-NL": "Over dit project",
		"pl-PL": "O tym projekcie",
		"pt-BR": "Sobre este projeto",
		"sv-SE": "Om projektet",
		"th-TH": "เกี่ยวกับโครงการนี้",
		"tr-TR": "Bu proje hakkında",
		"vi-VN": "Giới thiệu dự án",
		"zh-CN": "关于此项目",
		"zh-TW": "關於此專案",
	}
	for locale, want := range wants {
		catalog, err := loadHistoricalCatalog(t, locale)
		if locale == "zh-CN" {
			catalog, err = Load(locale)
		}
		if err != nil {
			t.Fatal(err)
		}
		got, err := catalog.Plain("header.about_project")
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s header.about_project = %q, want %q", locale, got, want)
		}
	}
}

func TestLoadFromFSUsesSuppliedCatalogFiles(t *testing.T) {
	en := historicalEnglishCatalogBytes(t)
	target, err := catalogFiles.ReadFile("tr-TR.json")
	if err != nil {
		t.Fatal(err)
	}
	target = bytes.Replace(target, []byte(`"Çalıştır"`), []byte(`"fixture-run-label"`), 1)
	loaded, err := LoadFromFS("tr-TR", fstest.MapFS{"en.json": {Data: en}, "tr-TR.json": {Data: target}})
	if err != nil {
		t.Fatal(err)
	}
	if got := loaded.Messages["editor.run"].Text; got != "fixture-run-label" {
		t.Fatalf("filesystem target=%q", got)
	}
	if _, err := LoadFromFS("tr-TR", fstest.MapFS{"en.json": {Data: en}, "tr-TR.json": {Data: []byte("{")}}); err == nil {
		t.Fatal("malformed filesystem catalog accepted")
	}
}

func TestLoadFromFSAcceptsArabicLanguageIdentity(t *testing.T) {
	en, err := catalogFiles.ReadFile("en.json")
	if err != nil {
		t.Fatal(err)
	}
	arabic := bytes.Replace(en, []byte(`"locale": "en"`), []byte(`"locale": "ar"`), 1)
	arabic = bytes.Replace(arabic, []byte(`"html_lang": "en"`), []byte(`"html_lang": "ar"`), 1)
	catalog, err := LoadFromFS("ar", fstest.MapFS{"en.json": {Data: en}, "ar.json": {Data: arabic}})
	if err != nil {
		t.Fatal(err)
	}
	if catalog.Locale != "ar" || catalog.HTMLLang != "ar" {
		t.Fatalf("Arabic catalog identity = locale %q, html_lang %q", catalog.Locale, catalog.HTMLLang)
	}
}

func TestBrazilianPortugueseCatalogMatchesEnglishSource(t *testing.T) {
	source, err := loadHistoricalCatalog(t, "en")
	if err != nil {
		t.Fatal(err)
	}
	portuguese, err := loadHistoricalCatalog(t, "pt-BR")
	if err != nil {
		t.Fatal(err)
	}
	if portuguese.HTMLLang != "pt-BR" {
		t.Fatalf("pt-BR HTMLLang = %q, want pt-BR", portuguese.HTMLLang)
	}
	if got, want := len(portuguese.Messages), historicalCatalogMessages; got != want {
		t.Fatalf("pt-BR message count = %d, want %d", got, want)
	}
	if err := validateCoverage(source, portuguese); err != nil {
		t.Fatalf("pt-BR coverage: %v", err)
	}
	placeholderRE := regexp.MustCompile(`\{[a-z][a-z0-9_]*\}`)
	markupRE := regexp.MustCompile(`<[^>]+>`)
	for key, sourceMessage := range source.Messages {
		message := portuguese.Messages[key]
		if got, want := strings.Join(placeholderRE.FindAllString(message.Text, -1), "\x00"), strings.Join(placeholderRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
			t.Errorf("pt-BR message %q placeholders = %q, want %q", key, got, want)
		}
		if sourceMessage.Kind == "rich" {
			if got, want := strings.Join(markupRE.FindAllString(message.Text, -1), "\x00"), strings.Join(markupRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
				t.Errorf("pt-BR rich message %q markup = %q, want %q", key, got, want)
			}
		}
		if message.Text == sourceMessage.Text && key != "footer.github" && key != "support.uid" {
			t.Errorf("pt-BR message %q duplicates English source text", key)
		}
		if strings.Contains(message.Text, "TODO") {
			t.Errorf("pt-BR message %q retains TODO", key)
		}
	}
	for key, want := range map[string]string{
		"editor.run": "Executar", "editor.format": "Formatar", "editor.reset": "Redefinir",
		"tour.title": "Um Tour por Go",
	} {
		if got := portuguese.Messages[key].Text; got != want {
			t.Errorf("pt-BR message %q = %q, want %q", key, got, want)
		}
	}
}

func TestDutchCatalogMatchesEnglishSource(t *testing.T) {
	source, err := loadHistoricalCatalog(t, "en")
	if err != nil {
		t.Fatal(err)
	}
	dutch, err := loadHistoricalCatalog(t, "nl-NL")
	if err != nil {
		t.Fatal(err)
	}
	if dutch.HTMLLang != "nl-NL" {
		t.Fatalf("nl-NL HTMLLang = %q, want nl-NL", dutch.HTMLLang)
	}
	if got, want := len(dutch.Messages), historicalCatalogMessages; got != want {
		t.Fatalf("nl-NL message count = %d, want %d", got, want)
	}
	if err := validateCoverage(source, dutch); err != nil {
		t.Fatalf("nl-NL coverage: %v", err)
	}
	for key, message := range dutch.Messages {
		if strings.Contains(message.Text, "TODO") {
			t.Errorf("nl-NL message %q retains TODO", key)
		}
	}
	for key, want := range map[string]string{
		"editor.run": "Uitvoeren", "editor.format": "Formatteren", "editor.reset": "Herstellen",
		"tour.title": "Een rondleiding door Go",
	} {
		if got := dutch.Messages[key].Text; got != want {
			t.Errorf("nl-NL message %q = %q, want %q", key, got, want)
		}
	}
}

func TestEditorToggleStatesAreLocalizedPerCatalog(t *testing.T) {
	wants := map[string][2]string{
		"en":    {"On", "Off"},
		"de-DE": {"Ein", "Aus"},
		"es-ES": {"Activado", "Desactivado"},
		"fr-FR": {"Activé", "Désactivé"},
		"hi-IN": {"चालू", "बंद"},
		"id-ID": {"Aktif", "Nonaktif"},
		"it-IT": {"Attivato", "Disattivato"},
		"ja-JP": {"オン", "オフ"},
		"ko-KR": {"켜기", "끄기"},
		"nl-NL": {"Aan", "Uit"},
		"pl-PL": {"Włączone", "Wyłączone"},
		"pt-BR": {"Ativado", "Desativado"},
		"sv-SE": {"På", "Av"},
		"th-TH": {"เปิด", "ปิด"},
		"tr-TR": {"Açık", "Kapalı"},
		"vi-VN": {"Bật", "Tắt"},
		"zh-CN": {"开启", "关闭"},
		"zh-TW": {"開", "關"},
	}
	for locale, want := range wants {
		catalog, err := loadHistoricalCatalog(t, locale)
		if locale == "zh-CN" {
			catalog, err = Load(locale)
		}
		if err != nil {
			t.Fatal(err)
		}
		for index, key := range []string{"editor.on", "editor.off"} {
			got, err := catalog.Plain(key)
			if err != nil {
				t.Fatal(err)
			}
			if got != want[index] {
				t.Errorf("%s %s = %q, want %q", locale, key, got, want[index])
			}
		}
	}
}

func TestTraditionalChineseCatalogMatchesEnglishSource(t *testing.T) {
	source, err := loadHistoricalCatalog(t, "en")
	if err != nil {
		t.Fatal(err)
	}
	traditionalChinese, err := loadHistoricalCatalog(t, "zh-TW")
	if err != nil {
		t.Fatal(err)
	}
	if traditionalChinese.Locale != "zh-TW" || traditionalChinese.HTMLLang != "zh-TW" {
		t.Fatalf("zh-TW identity = locale %q, html_lang %q", traditionalChinese.Locale, traditionalChinese.HTMLLang)
	}
	if got, want := len(traditionalChinese.Messages), historicalCatalogMessages; got != want {
		t.Fatalf("zh-TW message count = %d, want %d", got, want)
	}
	if err := validateCoverage(source, traditionalChinese); err != nil {
		t.Fatalf("zh-TW coverage: %v", err)
	}
	placeholderRE := regexp.MustCompile(`\{[a-z][a-z0-9_]*\}`)
	markupRE := regexp.MustCompile(`<[^>]+>`)
	for key, sourceMessage := range source.Messages {
		message := traditionalChinese.Messages[key]
		if got, want := strings.Join(placeholderRE.FindAllString(message.Text, -1), "\x00"), strings.Join(placeholderRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
			t.Errorf("zh-TW message %q placeholders = %q, want %q", key, got, want)
		}
		if sourceMessage.Kind == "rich" {
			if got, want := strings.Join(markupRE.FindAllString(message.Text, -1), "\x00"), strings.Join(markupRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
				t.Errorf("zh-TW rich message %q markup = %q, want %q", key, got, want)
			}
		}
		if strings.Contains(message.Text, "TODO") {
			t.Errorf("zh-TW message %q retains TODO", key)
		}
	}
	for key, want := range map[string]string{
		"editor.run": "執行", "editor.format": "格式化", "editor.reset": "重設",
		"tour.title": "Go 指南",
	} {
		if got := traditionalChinese.Messages[key].Text; got != want {
			t.Errorf("zh-TW message %q = %q, want %q", key, got, want)
		}
	}
}

func TestIndonesianCatalogMatchesEnglishSource(t *testing.T) {
	source, err := loadHistoricalCatalog(t, "en")
	if err != nil {
		t.Fatal(err)
	}
	indonesian, err := loadHistoricalCatalog(t, "id-ID")
	if err != nil {
		t.Fatal(err)
	}
	if indonesian.Locale != "id-ID" || indonesian.HTMLLang != "id-ID" {
		t.Fatalf("id-ID identity = locale %q, html_lang %q", indonesian.Locale, indonesian.HTMLLang)
	}
	if got, want := len(indonesian.Messages), historicalCatalogMessages; got != want {
		t.Fatalf("id-ID message count = %d, want %d", got, want)
	}
	if err := validateCoverage(source, indonesian); err != nil {
		t.Fatalf("id-ID coverage: %v", err)
	}
	placeholderRE := regexp.MustCompile(`\{[a-z][a-z0-9_]*\}`)
	markupRE := regexp.MustCompile(`<[^>]+>`)
	allowedUntranslatedNames := map[string]bool{
		"editor.format":       true,
		"footer.github":       true,
		"site.issue_feedback": true,
		"support.uid":         true,
	}
	for key, sourceMessage := range source.Messages {
		message := indonesian.Messages[key]
		if got, want := strings.Join(placeholderRE.FindAllString(message.Text, -1), "\x00"), strings.Join(placeholderRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
			t.Errorf("id-ID message %q placeholders = %q, want %q", key, got, want)
		}
		if sourceMessage.Kind == "rich" {
			if got, want := strings.Join(markupRE.FindAllString(message.Text, -1), "\x00"), strings.Join(markupRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
				t.Errorf("id-ID rich message %q markup = %q, want %q", key, got, want)
			}
		}
		if strings.Contains(message.Text, "TODO") {
			t.Errorf("id-ID message %q retains TODO", key)
		}
		if message.Text == sourceMessage.Text && !allowedUntranslatedNames[key] {
			t.Errorf("id-ID message %q duplicates English source text", key)
		}
	}
	for key, want := range map[string]string{
		"header.about_project":      "Tentang proyek ini",
		"editor.run":                "Jalankan",
		"editor.format":             "Format",
		"editor.reset":              "Atur ulang",
		"tour.title":                "Tur Bahasa Go",
		"tour.list_title":           "Daftar kursus — Tur Bahasa Go",
		"module.concurrency.title":  "Konkurensi",
		"support.translation_title": "Dukung versi Bahasa Indonesia",
	} {
		if got := indonesian.Messages[key].Text; got != want {
			t.Errorf("id-ID message %q = %q, want %q", key, got, want)
		}
	}
}

func TestVietnameseCatalogMatchesEnglishSource(t *testing.T) {
	source, err := loadHistoricalCatalog(t, "en")
	if err != nil {
		t.Fatal(err)
	}
	vietnamese, err := loadHistoricalCatalog(t, "vi-VN")
	if err != nil {
		t.Fatal(err)
	}
	if vietnamese.Locale != "vi-VN" || vietnamese.HTMLLang != "vi-VN" {
		t.Fatalf("vi-VN identity = locale %q, html_lang %q", vietnamese.Locale, vietnamese.HTMLLang)
	}
	if got, want := len(vietnamese.Messages), historicalCatalogMessages; got != want {
		t.Fatalf("vi-VN message count = %d, want %d", got, want)
	}
	if err := validateCoverage(source, vietnamese); err != nil {
		t.Fatalf("vi-VN coverage: %v", err)
	}
	placeholderRE := regexp.MustCompile(`\{[a-z][a-z0-9_]*\}`)
	markupRE := regexp.MustCompile(`<[^>]+>`)
	allowedUntranslatedNames := map[string]bool{
		"footer.github":         true,
		"module.generics.title": true,
		"site.issue_feedback":   true,
		"support.uid":           true,
	}
	for key, sourceMessage := range source.Messages {
		message := vietnamese.Messages[key]
		if got, want := strings.Join(placeholderRE.FindAllString(message.Text, -1), "\x00"), strings.Join(placeholderRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
			t.Errorf("vi-VN message %q placeholders = %q, want %q", key, got, want)
		}
		if sourceMessage.Kind == "rich" {
			if got, want := strings.Join(markupRE.FindAllString(message.Text, -1), "\x00"), strings.Join(markupRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
				t.Errorf("vi-VN rich message %q markup = %q, want %q", key, got, want)
			}
		}
		if strings.Contains(message.Text, "TODO") {
			t.Errorf("vi-VN message %q retains TODO", key)
		}
		if message.Text == sourceMessage.Text && !allowedUntranslatedNames[key] {
			t.Errorf("vi-VN message %q duplicates English source text", key)
		}
	}
	for key, want := range map[string]string{
		"header.about_project":      "Giới thiệu dự án",
		"editor.run":                "Chạy",
		"editor.format":             "Định dạng",
		"editor.reset":              "Đặt lại",
		"tour.title":                "Khám phá Go",
		"site.title":                "Dự án dịch đa ngôn ngữ Khám phá Go",
		"support.translation_title": "Ủng hộ phiên bản tiếng Việt",
	} {
		if got := vietnamese.Messages[key].Text; got != want {
			t.Errorf("vi-VN message %q = %q, want %q", key, got, want)
		}
	}
}

func TestThaiCatalogMatchesEnglishSource(t *testing.T) {
	source, err := loadHistoricalCatalog(t, "en")
	if err != nil {
		t.Fatal(err)
	}
	thai, err := loadHistoricalCatalog(t, "th-TH")
	if err != nil {
		t.Fatal(err)
	}
	if thai.Locale != "th-TH" || thai.HTMLLang != "th-TH" {
		t.Fatalf("th-TH identity = locale %q, html_lang %q", thai.Locale, thai.HTMLLang)
	}
	if got, want := len(thai.Messages), historicalCatalogMessages; got != want {
		t.Fatalf("th-TH message count = %d, want %d", got, want)
	}
	if err := validateCoverage(source, thai); err != nil {
		t.Fatalf("th-TH coverage: %v", err)
	}
	placeholderRE := regexp.MustCompile(`\{[a-z][a-z0-9_]*\}`)
	markupRE := regexp.MustCompile(`<[^>]+>`)
	allowedUntranslatedNames := map[string]bool{
		"footer.github":       true,
		"site.issue_feedback": true,
		"support.uid":         true,
	}
	for key, sourceMessage := range source.Messages {
		message := thai.Messages[key]
		if got, want := strings.Join(placeholderRE.FindAllString(message.Text, -1), "\x00"), strings.Join(placeholderRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
			t.Errorf("th-TH message %q placeholders = %q, want %q", key, got, want)
		}
		if sourceMessage.Kind == "rich" {
			if got, want := strings.Join(markupRE.FindAllString(message.Text, -1), "\x00"), strings.Join(markupRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
				t.Errorf("th-TH rich message %q markup = %q, want %q", key, got, want)
			}
		}
		if strings.Contains(message.Text, "TODO") {
			t.Errorf("th-TH message %q retains TODO", key)
		}
		if message.Text == sourceMessage.Text && !allowedUntranslatedNames[key] {
			t.Errorf("th-TH message %q duplicates English source text", key)
		}
	}
	for key, want := range map[string]string{
		"header.about_project":      "เกี่ยวกับโครงการนี้",
		"editor.run":                "รัน",
		"editor.format":             "จัดรูปแบบ",
		"editor.reset":              "รีเซ็ต",
		"tour.title":                "ทัวร์ภาษา Go",
		"site.title":                "โครงการแปลหลายภาษา ทัวร์ภาษา Go",
		"support.translation_title": "สนับสนุนเวอร์ชันภาษาไทย",
	} {
		if got := thai.Messages[key].Text; got != want {
			t.Errorf("th-TH message %q = %q, want %q", key, got, want)
		}
	}
}

func TestHindiCatalogMatchesEnglishSource(t *testing.T) {
	source, err := loadHistoricalCatalog(t, "en")
	if err != nil {
		t.Fatal(err)
	}
	hindi, err := loadHistoricalCatalog(t, "hi-IN")
	if err != nil {
		t.Fatal(err)
	}
	if hindi.Locale != "hi-IN" || hindi.HTMLLang != "hi-IN" {
		t.Fatalf("hi-IN identity = locale %q, html_lang %q", hindi.Locale, hindi.HTMLLang)
	}
	if got, want := len(hindi.Messages), historicalCatalogMessages; got != want {
		t.Fatalf("hi-IN message count = %d, want %d", got, want)
	}
	if err := validateCoverage(source, hindi); err != nil {
		t.Fatalf("hi-IN coverage: %v", err)
	}
	placeholderRE := regexp.MustCompile(`\{[a-z][a-z0-9_]*\}`)
	markupRE := regexp.MustCompile(`<[^>]+>`)
	allowedUntranslatedNames := map[string]bool{
		"footer.github":       true,
		"site.issue_feedback": true,
		"support.uid":         true,
	}
	for key, sourceMessage := range source.Messages {
		message := hindi.Messages[key]
		if got, want := strings.Join(placeholderRE.FindAllString(message.Text, -1), "\x00"), strings.Join(placeholderRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
			t.Errorf("hi-IN message %q placeholders = %q, want %q", key, got, want)
		}
		if sourceMessage.Kind == "rich" {
			if got, want := strings.Join(markupRE.FindAllString(message.Text, -1), "\x00"), strings.Join(markupRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
				t.Errorf("hi-IN rich message %q markup = %q, want %q", key, got, want)
			}
		}
		if strings.Contains(message.Text, "TODO") {
			t.Errorf("hi-IN message %q retains TODO", key)
		}
		if message.Text == sourceMessage.Text && !allowedUntranslatedNames[key] {
			t.Errorf("hi-IN message %q duplicates English source text", key)
		}
	}
	for key, want := range map[string]string{
		"header.about_project":      "इस परियोजना के बारे में",
		"editor.run":                "चलाएँ",
		"editor.format":             "फ़ॉर्मैट करें",
		"editor.reset":              "रीसेट करें",
		"tour.title":                "Go का टूर",
		"site.title":                "Go का टूर — बहुभाषी अनुवाद परियोजना",
		"support.translation_title": "अंग्रेज़ी संस्करण का समर्थन करें",
	} {
		if got := hindi.Messages[key].Text; got != want {
			t.Errorf("hi-IN message %q = %q, want %q", key, got, want)
		}
	}
}

func TestPolishCatalogMatchesEnglishSource(t *testing.T) {
	source, err := loadHistoricalCatalog(t, "en")
	if err != nil {
		t.Fatal(err)
	}
	polish, err := loadHistoricalCatalog(t, "pl-PL")
	if err != nil {
		t.Fatal(err)
	}
	if polish.HTMLLang != "pl-PL" {
		t.Fatalf("pl-PL HTMLLang = %q, want pl-PL", polish.HTMLLang)
	}
	if got, want := len(polish.Messages), historicalCatalogMessages; got != want {
		t.Fatalf("pl-PL message count = %d, want %d", got, want)
	}
	if err := validateCoverage(source, polish); err != nil {
		t.Fatalf("pl-PL coverage: %v", err)
	}
	placeholderRE := regexp.MustCompile(`\{[a-z][a-z0-9_]*\}`)
	markupRE := regexp.MustCompile(`<[^>]+>`)
	allowedUntranslatedNames := map[string]bool{
		"footer.github": true,
		"support.uid":   true,
	}
	for key, sourceMessage := range source.Messages {
		message := polish.Messages[key]
		if got, want := strings.Join(placeholderRE.FindAllString(message.Text, -1), "\x00"), strings.Join(placeholderRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
			t.Errorf("pl-PL message %q placeholders = %q, want %q", key, got, want)
		}
		if sourceMessage.Kind == "rich" {
			if got, want := strings.Join(markupRE.FindAllString(message.Text, -1), "\x00"), strings.Join(markupRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
				t.Errorf("pl-PL rich message %q markup = %q, want %q", key, got, want)
			}
		}
		if strings.Contains(message.Text, "TODO") {
			t.Errorf("pl-PL message %q retains TODO", key)
		}
		if message.Text == sourceMessage.Text && !allowedUntranslatedNames[key] {
			t.Errorf("pl-PL message %q duplicates English source text", key)
		}
	}
	for key, want := range map[string]string{
		"editor.run": "Uruchom", "editor.format": "Formatuj", "editor.reset": "Resetuj",
		"tour.title": "Przewodnik po Go",
	} {
		if got := polish.Messages[key].Text; got != want {
			t.Errorf("pl-PL message %q = %q, want %q", key, got, want)
		}
	}
}

func TestSwedishCatalogMatchesEnglishSource(t *testing.T) {
	source, err := loadHistoricalCatalog(t, "en")
	if err != nil {
		t.Fatal(err)
	}
	swedish, err := loadHistoricalCatalog(t, "sv-SE")
	if err != nil {
		t.Fatal(err)
	}
	if swedish.HTMLLang != "sv-SE" {
		t.Fatalf("sv-SE HTMLLang = %q, want sv-SE", swedish.HTMLLang)
	}
	if got, want := len(swedish.Messages), historicalCatalogMessages; got != want {
		t.Fatalf("sv-SE message count = %d, want %d", got, want)
	}
	if err := validateCoverage(source, swedish); err != nil {
		t.Fatalf("sv-SE coverage: %v", err)
	}
	placeholderRE := regexp.MustCompile(`\{[a-z][a-z0-9_]*\}`)
	markupRE := regexp.MustCompile(`<[^>]+>`)
	allowedUntranslatedNames := map[string]bool{
		"editor.syntax":       true,
		"footer.github":       true,
		"site.issue_feedback": true,
		"support.uid":         true,
	}
	for key, sourceMessage := range source.Messages {
		message := swedish.Messages[key]
		if got, want := strings.Join(placeholderRE.FindAllString(message.Text, -1), "\x00"), strings.Join(placeholderRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
			t.Errorf("sv-SE message %q placeholders = %q, want %q", key, got, want)
		}
		if sourceMessage.Kind == "rich" {
			if got, want := strings.Join(markupRE.FindAllString(message.Text, -1), "\x00"), strings.Join(markupRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
				t.Errorf("sv-SE rich message %q markup = %q, want %q", key, got, want)
			}
		}
		if strings.Contains(message.Text, "TODO") {
			t.Errorf("sv-SE message %q retains TODO", key)
		}
		if message.Text == sourceMessage.Text && !allowedUntranslatedNames[key] {
			t.Errorf("sv-SE message %q duplicates English source text", key)
		}
	}
	for key, want := range map[string]string{
		"editor.run": "Kör", "editor.format": "Formatera", "editor.reset": "Återställ",
		"tour.title": "En rundtur i Go",
	} {
		if got := swedish.Messages[key].Text; got != want {
			t.Errorf("sv-SE message %q = %q, want %q", key, got, want)
		}
	}
}

func TestTurkishCatalogMatchesEnglishSource(t *testing.T) {
	source, err := loadHistoricalCatalog(t, "en")
	if err != nil {
		t.Fatal(err)
	}
	turkish, err := loadHistoricalCatalog(t, "tr-TR")
	if err != nil {
		t.Fatal(err)
	}
	if turkish.HTMLLang != "tr-TR" {
		t.Fatalf("tr-TR HTMLLang = %q, want tr-TR", turkish.HTMLLang)
	}
	if got, want := len(turkish.Messages), historicalCatalogMessages; got != want {
		t.Fatalf("tr-TR message count = %d, want %d", got, want)
	}
	if err := validateCoverage(source, turkish); err != nil {
		t.Fatalf("tr-TR coverage: %v", err)
	}
	placeholderRE := regexp.MustCompile(`\{[a-z][a-z0-9_]*\}`)
	markupRE := regexp.MustCompile(`<[^>]+>`)
	allowedUntranslatedNames := map[string]bool{
		"footer.github":       true,
		"site.issue_feedback": true,
		"support.uid":         true,
	}
	for key, sourceMessage := range source.Messages {
		message := turkish.Messages[key]
		if got, want := strings.Join(placeholderRE.FindAllString(message.Text, -1), "\x00"), strings.Join(placeholderRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
			t.Errorf("tr-TR message %q placeholders = %q, want %q", key, got, want)
		}
		if sourceMessage.Kind == "rich" {
			if got, want := strings.Join(markupRE.FindAllString(message.Text, -1), "\x00"), strings.Join(markupRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
				t.Errorf("tr-TR rich message %q markup = %q, want %q", key, got, want)
			}
		}
		if strings.Contains(message.Text, "TODO") {
			t.Errorf("tr-TR message %q retains TODO", key)
		}
		if message.Text == sourceMessage.Text && !allowedUntranslatedNames[key] {
			t.Errorf("tr-TR message %q duplicates English source text", key)
		}
	}
	for key, want := range map[string]string{
		"editor.run": "Çalıştır", "editor.format": "Biçimlendir", "editor.reset": "Sıfırla",
		"tour.title": "Go Turu",
	} {
		if got := turkish.Messages[key].Text; got != want {
			t.Errorf("tr-TR message %q = %q, want %q", key, got, want)
		}
	}
}

func TestItalianCatalogMatchesEnglishSource(t *testing.T) {
	source, err := loadHistoricalCatalog(t, "en")
	if err != nil {
		t.Fatal(err)
	}
	italian, err := loadHistoricalCatalog(t, "it-IT")
	if err != nil {
		t.Fatal(err)
	}
	if italian.HTMLLang != "it-IT" {
		t.Fatalf("it-IT HTMLLang = %q, want it-IT", italian.HTMLLang)
	}
	if got, want := len(italian.Messages), historicalCatalogMessages; got != want {
		t.Fatalf("it-IT message count = %d, want %d", got, want)
	}
	if err := validateCoverage(source, italian); err != nil {
		t.Fatalf("it-IT coverage: %v", err)
	}
	for key, message := range italian.Messages {
		if strings.Contains(message.Text, "TODO") {
			t.Errorf("it-IT message %q retains TODO", key)
		}
	}
}

func TestFrenchCatalogMatchesEnglishSource(t *testing.T) {
	source, err := loadHistoricalCatalog(t, "en")
	if err != nil {
		t.Fatal(err)
	}
	french, err := loadHistoricalCatalog(t, "fr-FR")
	if err != nil {
		t.Fatal(err)
	}
	if french.HTMLLang != "fr-FR" {
		t.Fatalf("fr-FR HTMLLang = %q, want fr-FR", french.HTMLLang)
	}
	if got, want := len(french.Messages), historicalCatalogMessages; got != want {
		t.Fatalf("fr-FR message count = %d, want %d", got, want)
	}
	if err := validateCoverage(source, french); err != nil {
		t.Fatalf("fr-FR coverage: %v", err)
	}
	placeholderRE := regexp.MustCompile(`\{[a-z][a-z0-9_]*\}`)
	markupRE := regexp.MustCompile(`<[^>]+>`)
	allowedUntranslatedNames := map[string]bool{
		"site.issue_feedback": true,
		"footer.github":       true,
		"support.uid":         true,
	}
	for key, sourceMessage := range source.Messages {
		frenchMessage := french.Messages[key]
		if got, want := strings.Join(placeholderRE.FindAllString(frenchMessage.Text, -1), "\x00"), strings.Join(placeholderRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
			t.Errorf("fr-FR message %q placeholders = %q, want %q", key, got, want)
		}
		if sourceMessage.Kind == "rich" {
			if got, want := strings.Join(markupRE.FindAllString(frenchMessage.Text, -1), "\x00"), strings.Join(markupRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
				t.Errorf("fr-FR rich message %q markup = %q, want %q", key, got, want)
			}
		}
		if frenchMessage.Text == sourceMessage.Text && !allowedUntranslatedNames[key] {
			t.Errorf("fr-FR message %q duplicates English source text", key)
		}
	}
}

func TestGermanCatalogMatchesEnglishSource(t *testing.T) {
	source, err := loadHistoricalCatalog(t, "en")
	if err != nil {
		t.Fatal(err)
	}
	german, err := loadHistoricalCatalog(t, "de-DE")
	if err != nil {
		t.Fatal(err)
	}
	if german.HTMLLang != "de-DE" {
		t.Fatalf("de-DE HTMLLang = %q, want de-DE", german.HTMLLang)
	}
	if got, want := len(german.Messages), historicalCatalogMessages; got != want {
		t.Fatalf("de-DE message count = %d, want %d", got, want)
	}
	if err := validateCoverage(source, german); err != nil {
		t.Fatalf("de-DE coverage: %v", err)
	}
	placeholderRE := regexp.MustCompile(`\{[a-z][a-z0-9_]*\}`)
	markupRE := regexp.MustCompile(`<[^>]+>`)
	allowedUntranslatedNames := map[string]bool{
		"module.generics.title": true,
		"site.issue_feedback":   true,
		"footer.github":         true,
		"support.uid":           true,
	}
	for key, sourceMessage := range source.Messages {
		germanMessage := german.Messages[key]
		if got, want := strings.Join(placeholderRE.FindAllString(germanMessage.Text, -1), "\x00"), strings.Join(placeholderRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
			t.Errorf("de-DE message %q placeholders = %q, want %q", key, got, want)
		}
		if sourceMessage.Kind == "rich" {
			if got, want := strings.Join(markupRE.FindAllString(germanMessage.Text, -1), "\x00"), strings.Join(markupRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
				t.Errorf("de-DE rich message %q markup = %q, want %q", key, got, want)
			}
		}
		if germanMessage.Text == sourceMessage.Text && !allowedUntranslatedNames[key] {
			t.Errorf("de-DE message %q duplicates English source text", key)
		}
	}
}

func TestJapaneseCatalogMatchesEnglishSource(t *testing.T) {
	source, err := loadHistoricalCatalog(t, "en")
	if err != nil {
		t.Fatal(err)
	}
	japanese, err := loadHistoricalCatalog(t, "ja-JP")
	if err != nil {
		t.Fatal(err)
	}
	if japanese.HTMLLang != "ja-JP" {
		t.Fatalf("ja-JP HTMLLang = %q, want ja-JP", japanese.HTMLLang)
	}
	if got, want := len(japanese.Messages), historicalCatalogMessages; got != want {
		t.Fatalf("ja-JP message count = %d, want %d", got, want)
	}
	if err := validateCoverage(source, japanese); err != nil {
		t.Fatalf("ja-JP coverage: %v", err)
	}
	allowedUntranslatedNames := map[string]bool{
		"site.issue_feedback": true,
		"footer.github":       true,
		"support.uid":         true,
	}
	for key, sourceMessage := range source.Messages {
		if japanese.Messages[key].Text == sourceMessage.Text && !allowedUntranslatedNames[key] {
			t.Errorf("ja-JP message %q duplicates English source text", key)
		}
	}
}

func TestKoreanCatalogMatchesEnglishSource(t *testing.T) {
	source, err := loadHistoricalCatalog(t, "en")
	if err != nil {
		t.Fatal(err)
	}
	korean, err := loadHistoricalCatalog(t, "ko-KR")
	if err != nil {
		t.Fatal(err)
	}
	if korean.HTMLLang != "ko-KR" {
		t.Fatalf("ko-KR HTMLLang = %q, want ko-KR", korean.HTMLLang)
	}
	if got, want := len(korean.Messages), historicalCatalogMessages; got != want {
		t.Fatalf("ko-KR message count = %d, want %d", got, want)
	}
	if err := validateCoverage(source, korean); err != nil {
		t.Fatalf("ko-KR coverage: %v", err)
	}
	placeholderRE := regexp.MustCompile(`\{[a-z][a-z0-9_]*\}`)
	markupRE := regexp.MustCompile(`<[^>]+>`)
	allowedUntranslatedNames := map[string]bool{
		"site.issue_feedback": true,
		"footer.github":       true,
		"support.uid":         true,
	}
	for key, sourceMessage := range source.Messages {
		koreanMessage := korean.Messages[key]
		if got, want := strings.Join(placeholderRE.FindAllString(koreanMessage.Text, -1), "\x00"), strings.Join(placeholderRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
			t.Errorf("ko-KR message %q placeholders = %q, want %q", key, got, want)
		}
		if sourceMessage.Kind == "rich" {
			if got, want := strings.Join(markupRE.FindAllString(koreanMessage.Text, -1), "\x00"), strings.Join(markupRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
				t.Errorf("ko-KR rich message %q markup = %q, want %q", key, got, want)
			}
		}
		if koreanMessage.Text == sourceMessage.Text && !allowedUntranslatedNames[key] {
			t.Errorf("ko-KR message %q duplicates English source text", key)
		}
		if strings.Contains(koreanMessage.Text, "TODO") {
			t.Errorf("ko-KR message %q retains TODO", key)
		}
	}
}

func TestSpanishCatalogMatchesEnglishSource(t *testing.T) {
	source, err := loadHistoricalCatalog(t, "en")
	if err != nil {
		t.Fatal(err)
	}
	spanish, err := loadHistoricalCatalog(t, "es-ES")
	if err != nil {
		t.Fatal(err)
	}
	if spanish.HTMLLang != "es-ES" {
		t.Fatalf("es-ES HTMLLang = %q, want es-ES", spanish.HTMLLang)
	}
	if got, want := len(spanish.Messages), historicalCatalogMessages; got != want {
		t.Fatalf("es-ES message count = %d, want %d", got, want)
	}
	if err := validateCoverage(source, spanish); err != nil {
		t.Fatalf("es-ES coverage: %v", err)
	}
	placeholderRE := regexp.MustCompile(`\{[a-z][a-z0-9_]*\}`)
	markupRE := regexp.MustCompile(`<[^>]+>`)
	allowedUntranslatedNames := map[string]bool{
		"site.issue_feedback": true,
		"footer.github":       true,
		"support.uid":         true,
	}
	for key, sourceMessage := range source.Messages {
		spanishMessage := spanish.Messages[key]
		if got, want := strings.Join(placeholderRE.FindAllString(spanishMessage.Text, -1), "\x00"), strings.Join(placeholderRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
			t.Errorf("es-ES message %q placeholders = %q, want %q", key, got, want)
		}
		if sourceMessage.Kind == "rich" {
			if got, want := strings.Join(markupRE.FindAllString(spanishMessage.Text, -1), "\x00"), strings.Join(markupRE.FindAllString(sourceMessage.Text, -1), "\x00"); got != want {
				t.Errorf("es-ES rich message %q markup = %q, want %q", key, got, want)
			}
		}
		if spanishMessage.Text == sourceMessage.Text && !allowedUntranslatedNames[key] {
			t.Errorf("es-ES message %q duplicates English source text", key)
		}
		if strings.Contains(spanishMessage.Text, "TODO") {
			t.Errorf("es-ES message %q retains TODO", key)
		}
	}
}

func TestCatalogPlainIsSafeForTemplateUse(t *testing.T) {
	catalog := Catalog{Messages: map[string]Message{
		"message.value": {Kind: "plain", Text: `<script>alert("x")</script>`},
		"message.rich":  {Kind: "rich", Text: "<p>text</p>"},
	}}
	tmpl := template.Must(template.New("test").Funcs(template.FuncMap{"ui": catalog.Plain}).Parse(`{{ui "message.value"}}`))
	var out bytes.Buffer
	if err := tmpl.Execute(&out, nil); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), `&lt;script&gt;alert(&#34;x&#34;)&lt;/script&gt;`; got != want {
		t.Fatalf("template output = %q, want %q", got, want)
	}
	if _, err := catalog.Plain("missing.key"); err == nil {
		t.Error("Plain(missing.key) succeeded, want error")
	}
	if got, err := catalog.Rich("message.rich"); err != nil || got != "<p>text</p>" {
		t.Errorf("Rich(message.rich) = %q, %v", got, err)
	}
	for _, key := range []string{"missing.key", "message.value"} {
		if _, err := catalog.Rich(key); err == nil {
			t.Errorf("Rich(%q) succeeded, want error", key)
		}
	}
}

func TestValidationFailures(t *testing.T) {
	source := mustCatalog(t, `{"locale":"en","html_lang":"en","messages":{"message.one":{"kind":"plain","text":"One"},"message.two":{"kind":"rich","text":"<p>Two</p>"}}}`)
	cases := []struct {
		name       string
		data       string
		want       string
		parseFails bool
	}{
		{"missing key", `{"locale":"zh-CN","html_lang":"zh-CN","messages":{"message.one":{"kind":"plain","text":"一"}}}`, "missing keys: message.two", false},
		{"extra key", `{"locale":"zh-CN","html_lang":"zh-CN","messages":{"message.one":{"kind":"plain","text":"一"},"message.two":{"kind":"rich","text":"<p>二</p>"},"message.extra":{"kind":"plain","text":"额外"}}}`, "unknown keys: message.extra", false},
		{"kind mismatch", `{"locale":"zh-CN","html_lang":"zh-CN","messages":{"message.one":{"kind":"rich","text":"<p>一</p>"},"message.two":{"kind":"rich","text":"<p>二</p>"}}}`, "message kind mismatch: message.one", false},
		{"malformed JSON", `{`, "EOF", true},
		{"duplicate key", `{"locale":"zh-CN","html_lang":"zh-CN","messages":{"message.one":{"kind":"plain","text":"一"},"message.one":{"kind":"plain","text":"壹"}}}`, "duplicate message key \"message.one\"", true},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			catalog, err := parseCatalog([]byte(test.data))
			if test.parseFails {
				if err == nil || !strings.Contains(err.Error(), test.want) {
					t.Fatalf("parseCatalog error = %v, want %q", err, test.want)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseCatalog: %v", err)
			}
			err = validateCoverage(source, catalog)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("validateCoverage error = %v, want %q", err, test.want)
			}
		})
	}
}

func TestRichMarkupWhitelist(t *testing.T) {
	valid := `{"locale":"en","html_lang":"en","messages":{"message.rich":{"kind":"rich","text":"<p>Go <a href=\"https://go.dev\">Tour</a></p>"}}}`
	if _, err := parseCatalog([]byte(valid)); err != nil {
		t.Fatalf("parse valid rich catalog: %v", err)
	}
	for _, invalid := range []string{
		`{"locale":"en","html_lang":"en","messages":{"message.rich":{"kind":"rich","text":"<p><strong>Tour</strong></p>"}}}`,
		`{"locale":"en","html_lang":"en","messages":{"message.rich":{"kind":"rich","text":"<p><a href=\"https://example.com\">Tour</a></p>"}}}`,
	} {
		if _, err := parseCatalog([]byte(invalid)); err == nil || !strings.Contains(err.Error(), "unsupported markup") {
			t.Fatalf("parse invalid rich catalog error = %v", err)
		}
	}
}

func TestUnknownLocale(t *testing.T) {
	if _, err := Load("ja"); err == nil || !strings.Contains(err.Error(), "unknown UI locale") {
		t.Fatalf("Load(ja) error = %v, want unknown locale", err)
	}
}

func TestLocaleSyntax(t *testing.T) {
	for _, locale := range []string{"en", "ja", "ko", "zh-CN", "zh-Hant", "zh-Hans", "pt-BR"} {
		if !localePattern.MatchString(locale) {
			t.Errorf("localePattern does not accept %q", locale)
		}
	}
	for _, locale := range []string{"", "/", `\\`, "..", "zh/../CN", ".zh", "zh.", "-zh", "zh-", "zh--Hant"} {
		if localePattern.MatchString(locale) {
			t.Errorf("localePattern accepts unsafe locale %q", locale)
		}
	}
}

func TestLoadDiscoversEmbeddedStyleLocaleFile(t *testing.T) {
	files := fstest.MapFS{
		"en.json":      {Data: []byte(`{"locale":"en","html_lang":"en","messages":{"message.one":{"kind":"plain","text":"One"}}}`)},
		"zh-Hant.json": {Data: []byte(`{"locale":"zh-Hant","html_lang":"zh-Hant","messages":{"message.one":{"kind":"plain","text":"一"}}}`)},
	}
	catalog, err := load("zh-Hant", files)
	if err != nil {
		t.Fatalf("load auto-discovered zh-Hant.json: %v", err)
	}
	if got := catalog.Messages["message.one"].Text; got != "一" {
		t.Fatalf("zh-Hant message = %q, want 一", got)
	}
}

func mustCatalog(t *testing.T, text string) Catalog {
	t.Helper()
	catalog, err := parseCatalog([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return catalog
}
