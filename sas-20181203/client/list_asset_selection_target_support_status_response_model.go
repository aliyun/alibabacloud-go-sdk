// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAssetSelectionTargetSupportStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAssetSelectionTargetSupportStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAssetSelectionTargetSupportStatusResponse
	GetStatusCode() *int32
	SetBody(v *ListAssetSelectionTargetSupportStatusResponseBody) *ListAssetSelectionTargetSupportStatusResponse
	GetBody() *ListAssetSelectionTargetSupportStatusResponseBody
}

type ListAssetSelectionTargetSupportStatusResponse struct {
	Headers    map[string]*string                                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAssetSelectionTargetSupportStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAssetSelectionTargetSupportStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAssetSelectionTargetSupportStatusResponse) GoString() string {
	return s.String()
}

func (s *ListAssetSelectionTargetSupportStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAssetSelectionTargetSupportStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAssetSelectionTargetSupportStatusResponse) GetBody() *ListAssetSelectionTargetSupportStatusResponseBody {
	return s.Body
}

func (s *ListAssetSelectionTargetSupportStatusResponse) SetHeaders(v map[string]*string) *ListAssetSelectionTargetSupportStatusResponse {
	s.Headers = v
	return s
}

func (s *ListAssetSelectionTargetSupportStatusResponse) SetStatusCode(v int32) *ListAssetSelectionTargetSupportStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAssetSelectionTargetSupportStatusResponse) SetBody(v *ListAssetSelectionTargetSupportStatusResponseBody) *ListAssetSelectionTargetSupportStatusResponse {
	s.Body = v
	return s
}

func (s *ListAssetSelectionTargetSupportStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
