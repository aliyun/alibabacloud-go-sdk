// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetKgDataClearResultResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetKgDataClearResultResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetKgDataClearResultResponse
	GetStatusCode() *int32
	SetBody(v *GetKgDataClearResultResponseBody) *GetKgDataClearResultResponse
	GetBody() *GetKgDataClearResultResponseBody
}

type GetKgDataClearResultResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetKgDataClearResultResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetKgDataClearResultResponse) String() string {
	return dara.Prettify(s)
}

func (s GetKgDataClearResultResponse) GoString() string {
	return s.String()
}

func (s *GetKgDataClearResultResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetKgDataClearResultResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetKgDataClearResultResponse) GetBody() *GetKgDataClearResultResponseBody {
	return s.Body
}

func (s *GetKgDataClearResultResponse) SetHeaders(v map[string]*string) *GetKgDataClearResultResponse {
	s.Headers = v
	return s
}

func (s *GetKgDataClearResultResponse) SetStatusCode(v int32) *GetKgDataClearResultResponse {
	s.StatusCode = &v
	return s
}

func (s *GetKgDataClearResultResponse) SetBody(v *GetKgDataClearResultResponseBody) *GetKgDataClearResultResponse {
	s.Body = v
	return s
}

func (s *GetKgDataClearResultResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
