// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchSaveDataPermissionCustomerIdentitiesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *BatchSaveDataPermissionCustomerIdentitiesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *BatchSaveDataPermissionCustomerIdentitiesResponse
	GetStatusCode() *int32
	SetBody(v *BatchSaveDataPermissionCustomerIdentitiesResponseBody) *BatchSaveDataPermissionCustomerIdentitiesResponse
	GetBody() *BatchSaveDataPermissionCustomerIdentitiesResponseBody
}

type BatchSaveDataPermissionCustomerIdentitiesResponse struct {
	Headers    map[string]*string                                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *BatchSaveDataPermissionCustomerIdentitiesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s BatchSaveDataPermissionCustomerIdentitiesResponse) String() string {
	return dara.Prettify(s)
}

func (s BatchSaveDataPermissionCustomerIdentitiesResponse) GoString() string {
	return s.String()
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponse) GetBody() *BatchSaveDataPermissionCustomerIdentitiesResponseBody {
	return s.Body
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponse) SetHeaders(v map[string]*string) *BatchSaveDataPermissionCustomerIdentitiesResponse {
	s.Headers = v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponse) SetStatusCode(v int32) *BatchSaveDataPermissionCustomerIdentitiesResponse {
	s.StatusCode = &v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponse) SetBody(v *BatchSaveDataPermissionCustomerIdentitiesResponseBody) *BatchSaveDataPermissionCustomerIdentitiesResponse {
	s.Body = v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
