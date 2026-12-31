// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRefreshTableMetadataResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RefreshTableMetadataResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RefreshTableMetadataResponse
	GetStatusCode() *int32
	SetBody(v *RefreshTableMetadataResponseBody) *RefreshTableMetadataResponse
	GetBody() *RefreshTableMetadataResponseBody
}

type RefreshTableMetadataResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RefreshTableMetadataResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RefreshTableMetadataResponse) String() string {
	return dara.Prettify(s)
}

func (s RefreshTableMetadataResponse) GoString() string {
	return s.String()
}

func (s *RefreshTableMetadataResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RefreshTableMetadataResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RefreshTableMetadataResponse) GetBody() *RefreshTableMetadataResponseBody {
	return s.Body
}

func (s *RefreshTableMetadataResponse) SetHeaders(v map[string]*string) *RefreshTableMetadataResponse {
	s.Headers = v
	return s
}

func (s *RefreshTableMetadataResponse) SetStatusCode(v int32) *RefreshTableMetadataResponse {
	s.StatusCode = &v
	return s
}

func (s *RefreshTableMetadataResponse) SetBody(v *RefreshTableMetadataResponseBody) *RefreshTableMetadataResponse {
	s.Body = v
	return s
}

func (s *RefreshTableMetadataResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
