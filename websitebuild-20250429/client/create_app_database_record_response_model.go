// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAppDatabaseRecordResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateAppDatabaseRecordResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateAppDatabaseRecordResponse
	GetStatusCode() *int32
	SetBody(v *CreateAppDatabaseRecordResponseBody) *CreateAppDatabaseRecordResponse
	GetBody() *CreateAppDatabaseRecordResponseBody
}

type CreateAppDatabaseRecordResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateAppDatabaseRecordResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateAppDatabaseRecordResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateAppDatabaseRecordResponse) GoString() string {
	return s.String()
}

func (s *CreateAppDatabaseRecordResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateAppDatabaseRecordResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateAppDatabaseRecordResponse) GetBody() *CreateAppDatabaseRecordResponseBody {
	return s.Body
}

func (s *CreateAppDatabaseRecordResponse) SetHeaders(v map[string]*string) *CreateAppDatabaseRecordResponse {
	s.Headers = v
	return s
}

func (s *CreateAppDatabaseRecordResponse) SetStatusCode(v int32) *CreateAppDatabaseRecordResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateAppDatabaseRecordResponse) SetBody(v *CreateAppDatabaseRecordResponseBody) *CreateAppDatabaseRecordResponse {
	s.Body = v
	return s
}

func (s *CreateAppDatabaseRecordResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
