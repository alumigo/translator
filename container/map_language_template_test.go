package container

import (
	"testing"

	"github.com/alumigo/conversion"
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"
)

func TestMapCompatibility(t *testing.T) {

	//var _ container.MapContainer[[]language.Tag, any] = &MapLanguageTemplate[any]{}

	var _ conversion.Conversion[[]language.Tag, any] = &MapLanguageTemplate[any]{}

}

func TestMapWithDefaultValue(t *testing.T) {

	tests := []struct {
		name      string
		paramData map[language.Tag]string
		defaults  string
		paramGet  []language.Tag
		resultGet string
		resultOk  bool
		resultErr error
	}{

		{
			name: "exist",
			paramData: map[language.Tag]string{
				language.English: "en",
				language.Chinese: "cn",
			},
			defaults:  "default",
			paramGet:  []language.Tag{language.English},
			resultGet: "en",
			resultOk:  true,
		},
		{
			name: "default",
			paramData: map[language.Tag]string{
				language.English: "en",
				language.Chinese: "cn",
			},
			defaults:  "default",
			paramGet:  []language.Tag{language.Japanese},
			resultGet: "default",
			resultOk:  true,
		},
	}

	for _, tc := range tests {

		t.Run(tc.name, func(t *testing.T) {

			{ // ctor

				maps := NewMapLanguageWithDefault(tc.paramData, tc.defaults, nil)
				{
					assert.Equal(t, maps.Get(), tc.paramData)

					result, ok, err := maps.Convert(tc.paramGet)
					assert.Equal(t, tc.resultGet, result)
					assert.Equal(t, tc.resultOk, ok)
					assert.Equal(t, tc.resultErr, err)
				}

				{
					assert.Equal(t, maps.GetAny(), tc.paramData)

					result, ok, err := maps.ConvertAny(tc.paramGet)
					assert.Equal(t, tc.resultGet, result)
					assert.Equal(t, tc.resultOk, ok)
					assert.Equal(t, tc.resultErr, err)
				}

			}
			//{ // setter
			//
			//	maps := NewMapLanguageWithDefault(nil, tc.defaults, nil)
			//
			//	for k, v := range tc.paramData {
			//		assert.NoError(t, maps.SetItemAny(k, v))
			//	}
			//
			//	assert.Equal(t, maps.GetAny(), tc.paramData)
			//
			//	{
			//		result, ok, err := maps.GetItemAny(tc.paramGet)
			//		assert.Equal(t, tc.resultGet, result)
			//		assert.Equal(t, tc.resultOk, ok)
			//		assert.Equal(t, tc.resultErr, err)
			//	}
			//	{
			//		result, ok, err := maps.GetItem(tc.paramGet)
			//		assert.Equal(t, tc.resultGet, result)
			//		assert.Equal(t, tc.resultOk, ok)
			//		assert.Equal(t, tc.resultErr, err)
			//	}
			//
			//}

		})
	}

}

//func TestMapWithDefaultLang(t *testing.T) {
//
//	tests := []struct {
//		name      string
//		paramData map[language.Tag]string
//		defaults  language.Tag
//		paramGet  []language.Tag
//		resultGet string
//		resultOk  bool
//		resultErr error
//	}{
//
//		{
//			name: "exist",
//			paramData: map[language.Tag]string{
//				language.English: "en",
//				language.Chinese: "cn",
//			},
//			defaults:  language.English,
//			paramGet:  []language.Tag{language.English},
//			resultGet: "en",
//			resultOk:  true,
//		},
//		{
//			name: "default",
//			paramData: map[language.Tag]string{
//				language.English: "en",
//				language.Chinese: "cn",
//			},
//			defaults:  language.English,
//			paramGet:  []language.Tag{language.Japanese},
//			resultGet: "en",
//			resultOk:  true,
//		},
//		{
//			name: "default not exist",
//			paramData: map[language.Tag]string{
//				language.English: "en",
//				language.Chinese: "cn",
//			},
//			defaults:  language.German,
//			paramGet:  []language.Tag{language.Japanese},
//			resultGet: "",
//			resultOk:  false,
//		},
//	}
//
//	for _, tc := range tests {
//
//		t.Run(tc.name, func(t *testing.T) {
//
//			maps := NewMapLanguageWithDefaultLanguage(tc.paramData, tc.defaults, nil)
//
//			assert.Equal(t, maps.GetAny(), tc.paramData)
//
//			{
//				result, ok, err := maps.GetItemAny(tc.paramGet)
//				assert.Equal(t, tc.resultGet, result)
//				assert.Equal(t, tc.resultOk, ok)
//				assert.Equal(t, tc.resultErr, err)
//			}
//			{
//				result, ok, err := maps.GetItem(tc.paramGet)
//				assert.Equal(t, tc.resultGet, result)
//				assert.Equal(t, tc.resultOk, ok)
//				assert.Equal(t, tc.resultErr, err)
//			}
//
//		})
//	}
//
//}
