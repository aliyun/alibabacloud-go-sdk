// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAppDatabaseRecordResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAppDatabaseRecordResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAppDatabaseRecordResponse
	GetStatusCode() *int32
	SetBody(v *GetAppDatabaseRecordResponseBody) *GetAppDatabaseRecordResponse
	GetBody() *GetAppDatabaseRecordResponseBody
}

type GetAppDatabaseRecordResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAppDatabaseRecordResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAppDatabaseRecordResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAppDatabaseRecordResponse) GoString() string {
	return s.String()
}

func (s *GetAppDatabaseRecordResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAppDatabaseRecordResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAppDatabaseRecordResponse) GetBody() *GetAppDatabaseRecordResponseBody {
	return s.Body
}

func (s *GetAppDatabaseRecordResponse) SetHeaders(v map[string]*string) *GetAppDatabaseRecordResponse {
	s.Headers = v
	return s
}

func (s *GetAppDatabaseRecordResponse) SetStatusCode(v int32) *GetAppDatabaseRecordResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAppDatabaseRecordResponse) SetBody(v *GetAppDatabaseRecordResponseBody) *GetAppDatabaseRecordResponse {
	s.Body = v
	return s
}

func (s *GetAppDatabaseRecordResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
