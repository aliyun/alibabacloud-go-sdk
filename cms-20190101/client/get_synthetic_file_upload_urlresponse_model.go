// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSyntheticFileUploadURLResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetSyntheticFileUploadURLResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetSyntheticFileUploadURLResponse
	GetStatusCode() *int32
	SetBody(v *GetSyntheticFileUploadURLResponseBody) *GetSyntheticFileUploadURLResponse
	GetBody() *GetSyntheticFileUploadURLResponseBody
}

type GetSyntheticFileUploadURLResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetSyntheticFileUploadURLResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetSyntheticFileUploadURLResponse) String() string {
	return dara.Prettify(s)
}

func (s GetSyntheticFileUploadURLResponse) GoString() string {
	return s.String()
}

func (s *GetSyntheticFileUploadURLResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetSyntheticFileUploadURLResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetSyntheticFileUploadURLResponse) GetBody() *GetSyntheticFileUploadURLResponseBody {
	return s.Body
}

func (s *GetSyntheticFileUploadURLResponse) SetHeaders(v map[string]*string) *GetSyntheticFileUploadURLResponse {
	s.Headers = v
	return s
}

func (s *GetSyntheticFileUploadURLResponse) SetStatusCode(v int32) *GetSyntheticFileUploadURLResponse {
	s.StatusCode = &v
	return s
}

func (s *GetSyntheticFileUploadURLResponse) SetBody(v *GetSyntheticFileUploadURLResponseBody) *GetSyntheticFileUploadURLResponse {
	s.Body = v
	return s
}

func (s *GetSyntheticFileUploadURLResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
