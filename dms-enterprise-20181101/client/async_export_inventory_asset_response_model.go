// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAsyncExportInventoryAssetResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AsyncExportInventoryAssetResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AsyncExportInventoryAssetResponse
	GetStatusCode() *int32
	SetBody(v *AsyncExportInventoryAssetResponseBody) *AsyncExportInventoryAssetResponse
	GetBody() *AsyncExportInventoryAssetResponseBody
}

type AsyncExportInventoryAssetResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AsyncExportInventoryAssetResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AsyncExportInventoryAssetResponse) String() string {
	return dara.Prettify(s)
}

func (s AsyncExportInventoryAssetResponse) GoString() string {
	return s.String()
}

func (s *AsyncExportInventoryAssetResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AsyncExportInventoryAssetResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AsyncExportInventoryAssetResponse) GetBody() *AsyncExportInventoryAssetResponseBody {
	return s.Body
}

func (s *AsyncExportInventoryAssetResponse) SetHeaders(v map[string]*string) *AsyncExportInventoryAssetResponse {
	s.Headers = v
	return s
}

func (s *AsyncExportInventoryAssetResponse) SetStatusCode(v int32) *AsyncExportInventoryAssetResponse {
	s.StatusCode = &v
	return s
}

func (s *AsyncExportInventoryAssetResponse) SetBody(v *AsyncExportInventoryAssetResponseBody) *AsyncExportInventoryAssetResponse {
	s.Body = v
	return s
}

func (s *AsyncExportInventoryAssetResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
