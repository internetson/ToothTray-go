package tray

import (
	"reflect"
	"testing"
)

// TestTranslationsComplete ensures every UI string exists in every language.
func TestTranslationsComplete(t *testing.T) {
	for _, lang := range []language{langRU, langEN} {
		s, ok := translations[lang]
		if !ok {
			t.Fatalf("no translations for language %q", lang)
		}

		v := reflect.ValueOf(s)
		typ := v.Type()
		for i := 0; i < v.NumField(); i++ {
			if v.Field(i).String() == "" {
				t.Errorf("%s: missing translation for %s", lang, typ.Field(i).Name)
			}
		}
	}
}
