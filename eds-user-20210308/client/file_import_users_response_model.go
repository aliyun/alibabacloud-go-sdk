// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFileImportUsersResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *FileImportUsersResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *FileImportUsersResponse
	GetStatusCode() *int32
	SetBody(v *FileImportUsersResponseBody) *FileImportUsersResponse
	GetBody() *FileImportUsersResponseBody
}

type FileImportUsersResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *FileImportUsersResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s FileImportUsersResponse) String() string {
	return dara.Prettify(s)
}

func (s FileImportUsersResponse) GoString() string {
	return s.String()
}

func (s *FileImportUsersResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *FileImportUsersResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *FileImportUsersResponse) GetBody() *FileImportUsersResponseBody {
	return s.Body
}

func (s *FileImportUsersResponse) SetHeaders(v map[string]*string) *FileImportUsersResponse {
	s.Headers = v
	return s
}

func (s *FileImportUsersResponse) SetStatusCode(v int32) *FileImportUsersResponse {
	s.StatusCode = &v
	return s
}

func (s *FileImportUsersResponse) SetBody(v *FileImportUsersResponseBody) *FileImportUsersResponse {
	s.Body = v
	return s
}

func (s *FileImportUsersResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
