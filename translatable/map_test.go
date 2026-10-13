package translatable

//
//import (
//	"testing"
//
//	"github.com/alumigo/container"
//	"github.com/stretchr/testify/assert"
//	"golang.org/x/text/language"
//)
//
//func TestMapCompatibility(t *testing.T) {
//
//	var ContainerT container.MapContainerT[language.Tag, any]
//	ContainerT = &Map[any]{}
//	_ = ContainerT
//
//}
//
//func TestMap(t *testing.T) {
//
//	tests := []struct {
//		name      string
//		paramData map[language.Tag]string
//		defaults  string
//		paramGet  language.Tag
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
//			defaults:  "default",
//			paramGet:  language.English,
//			resultGet: "en",
//			resultOk:  true,
//		},
//		{
//			name: "default",
//			paramData: map[language.Tag]string{
//				language.English: "en",
//				language.Chinese: "cn",
//			},
//			defaults:  "default",
//			paramGet:  language.Japanese,
//			resultGet: "default",
//			resultOk:  true,
//		},
//	}
//
//	for _, tc := range tests {
//
//		t.Run(tc.name, func(t *testing.T) {
//
//			{ // ctor
//
//				maps := NewMap(tc.paramData, "default", nil)
//
//				assert.Equal(t, maps.Get(), tc.paramData)
//
//				{
//					result, ok, err := maps.GetItem(tc.paramGet)
//					assert.Equal(t, tc.resultGet, result)
//					assert.Equal(t, tc.resultOk, ok)
//					assert.Equal(t, tc.resultErr, err)
//				}
//				{
//					result, ok, err := maps.GetItemT(tc.paramGet)
//					assert.Equal(t, tc.resultGet, result)
//					assert.Equal(t, tc.resultOk, ok)
//					assert.Equal(t, tc.resultErr, err)
//				}
//
//			}
//			{ // setter
//
//				maps := NewMap(nil, "default", nil)
//
//				for k, v := range tc.paramData {
//					assert.NoError(t, maps.SetItem(k, v))
//				}
//
//				assert.Equal(t, maps.Get(), tc.paramData)
//
//				{
//					result, ok, err := maps.GetItem(tc.paramGet)
//					assert.Equal(t, tc.resultGet, result)
//					assert.Equal(t, tc.resultOk, ok)
//					assert.Equal(t, tc.resultErr, err)
//				}
//				{
//					result, ok, err := maps.GetItemT(tc.paramGet)
//					assert.Equal(t, tc.resultGet, result)
//					assert.Equal(t, tc.resultOk, ok)
//					assert.Equal(t, tc.resultErr, err)
//				}
//
//			}
//
//		})
//	}
//
//}
