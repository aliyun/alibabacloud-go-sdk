// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteWorkspaceCrossAccountAcrConfigResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteWorkspaceCrossAccountAcrConfigResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteWorkspaceCrossAccountAcrConfigResponse
	GetStatusCode() *int32
	SetBody(v *DeleteWorkspaceCrossAccountAcrConfigResponseBody) *DeleteWorkspaceCrossAccountAcrConfigResponse
	GetBody() *DeleteWorkspaceCrossAccountAcrConfigResponseBody
}

type DeleteWorkspaceCrossAccountAcrConfigResponse struct {
	Headers    map[string]*string                                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteWorkspaceCrossAccountAcrConfigResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteWorkspaceCrossAccountAcrConfigResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteWorkspaceCrossAccountAcrConfigResponse) GoString() string {
	return s.String()
}

func (s *DeleteWorkspaceCrossAccountAcrConfigResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteWorkspaceCrossAccountAcrConfigResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteWorkspaceCrossAccountAcrConfigResponse) GetBody() *DeleteWorkspaceCrossAccountAcrConfigResponseBody {
	return s.Body
}

func (s *DeleteWorkspaceCrossAccountAcrConfigResponse) SetHeaders(v map[string]*string) *DeleteWorkspaceCrossAccountAcrConfigResponse {
	s.Headers = v
	return s
}

func (s *DeleteWorkspaceCrossAccountAcrConfigResponse) SetStatusCode(v int32) *DeleteWorkspaceCrossAccountAcrConfigResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteWorkspaceCrossAccountAcrConfigResponse) SetBody(v *DeleteWorkspaceCrossAccountAcrConfigResponseBody) *DeleteWorkspaceCrossAccountAcrConfigResponse {
	s.Body = v
	return s
}

func (s *DeleteWorkspaceCrossAccountAcrConfigResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
