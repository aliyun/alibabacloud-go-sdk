// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateCaasmAssetStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateCaasmAssetStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateCaasmAssetStatusResponse
	GetStatusCode() *int32
	SetBody(v *UpdateCaasmAssetStatusResponseBody) *UpdateCaasmAssetStatusResponse
	GetBody() *UpdateCaasmAssetStatusResponseBody
}

type UpdateCaasmAssetStatusResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateCaasmAssetStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateCaasmAssetStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateCaasmAssetStatusResponse) GoString() string {
	return s.String()
}

func (s *UpdateCaasmAssetStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateCaasmAssetStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateCaasmAssetStatusResponse) GetBody() *UpdateCaasmAssetStatusResponseBody {
	return s.Body
}

func (s *UpdateCaasmAssetStatusResponse) SetHeaders(v map[string]*string) *UpdateCaasmAssetStatusResponse {
	s.Headers = v
	return s
}

func (s *UpdateCaasmAssetStatusResponse) SetStatusCode(v int32) *UpdateCaasmAssetStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateCaasmAssetStatusResponse) SetBody(v *UpdateCaasmAssetStatusResponseBody) *UpdateCaasmAssetStatusResponse {
	s.Body = v
	return s
}

func (s *UpdateCaasmAssetStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
