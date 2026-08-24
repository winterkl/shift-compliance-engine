package reflect_utils

import "reflect"

func GetObjectName(object interface{}) string {
	objType := reflect.TypeOf(object)
	if objType.Kind() == reflect.Ptr {
		objType = objType.Elem()
	}
	return objType.Name()
}
