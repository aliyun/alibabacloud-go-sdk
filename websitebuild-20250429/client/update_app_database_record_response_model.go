// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAppDatabaseRecordResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateAppDatabaseRecordResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateAppDatabaseRecordResponse
	GetStatusCode() *int32
	SetBody(v *UpdateAppDatabaseRecordResponseBody) *UpdateAppDatabaseRecordResponse
	GetBody() *UpdateAppDatabaseRecordResponseBody
}

type UpdateAppDatabaseRecordResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateAppDatabaseRecordResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateAppDatabaseRecordResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateAppDatabaseRecordResponse) GoString() string {
	return s.String()
}

func (s *UpdateAppDatabaseRecordResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateAppDatabaseRecordResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateAppDatabaseRecordResponse) GetBody() *UpdateAppDatabaseRecordResponseBody {
	return s.Body
}

func (s *UpdateAppDatabaseRecordResponse) SetHeaders(v map[string]*string) *UpdateAppDatabaseRecordResponse {
	s.Headers = v
	return s
}

func (s *UpdateAppDatabaseRecordResponse) SetStatusCode(v int32) *UpdateAppDatabaseRecordResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateAppDatabaseRecordResponse) SetBody(v *UpdateAppDatabaseRecordResponseBody) *UpdateAppDatabaseRecordResponse {
	s.Body = v
	return s
}

func (s *UpdateAppDatabaseRecordResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
