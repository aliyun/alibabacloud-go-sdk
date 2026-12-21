// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetServiceDictionaryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMetaKeys(v map[string]interface{}) *GetServiceDictionaryRequest
	GetMetaKeys() map[string]interface{}
	SetMetaType(v string) *GetServiceDictionaryRequest
	GetMetaType() *string
}

type GetServiceDictionaryRequest struct {
	// The metadata dictionary codes to query. The key of the object is the application ID (PID), and the value is a list of dictionary code strings to query for the application.
	//
	// example:
	//
	// {"app1":["exc1"]}
	MetaKeys map[string]interface{} `json:"metaKeys,omitempty" xml:"metaKeys,omitempty"`
	// The type of the dictionary to query. Valid values: `exception` (exception), `exceptionType` (exception type), `exceptionMessage` (exception message), `sql` (SQL statement), and `api` (API operation).
	//
	// This parameter is required.
	//
	// example:
	//
	// exception
	MetaType *string `json:"metaType,omitempty" xml:"metaType,omitempty"`
}

func (s GetServiceDictionaryRequest) String() string {
	return dara.Prettify(s)
}

func (s GetServiceDictionaryRequest) GoString() string {
	return s.String()
}

func (s *GetServiceDictionaryRequest) GetMetaKeys() map[string]interface{} {
	return s.MetaKeys
}

func (s *GetServiceDictionaryRequest) GetMetaType() *string {
	return s.MetaType
}

func (s *GetServiceDictionaryRequest) SetMetaKeys(v map[string]interface{}) *GetServiceDictionaryRequest {
	s.MetaKeys = v
	return s
}

func (s *GetServiceDictionaryRequest) SetMetaType(v string) *GetServiceDictionaryRequest {
	s.MetaType = &v
	return s
}

func (s *GetServiceDictionaryRequest) Validate() error {
	return dara.Validate(s)
}
