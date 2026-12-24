// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRefreshTableStorageResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RefreshTableStorageResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RefreshTableStorageResponse
	GetStatusCode() *int32
}

type RefreshTableStorageResponse struct {
	Headers    map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
}

func (s RefreshTableStorageResponse) String() string {
	return dara.Prettify(s)
}

func (s RefreshTableStorageResponse) GoString() string {
	return s.String()
}

func (s *RefreshTableStorageResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RefreshTableStorageResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RefreshTableStorageResponse) SetHeaders(v map[string]*string) *RefreshTableStorageResponse {
	s.Headers = v
	return s
}

func (s *RefreshTableStorageResponse) SetStatusCode(v int32) *RefreshTableStorageResponse {
	s.StatusCode = &v
	return s
}

func (s *RefreshTableStorageResponse) Validate() error {
	return dara.Validate(s)
}
