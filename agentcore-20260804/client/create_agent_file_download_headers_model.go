// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAgentFileDownloadHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *CreateAgentFileDownloadHeaders
	GetCommonHeaders() map[string]*string
	SetIdempotencyKey(v string) *CreateAgentFileDownloadHeaders
	GetIdempotencyKey() *string
}

type CreateAgentFileDownloadHeaders struct {
	CommonHeaders map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	// The idempotency key for the operation. When retrying a timed-out request, reuse the original key and parameters.
	//
	// This parameter is required.
	//
	// example:
	//
	// file-op-01
	IdempotencyKey *string `json:"Idempotency-Key,omitempty" xml:"Idempotency-Key,omitempty"`
}

func (s CreateAgentFileDownloadHeaders) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentFileDownloadHeaders) GoString() string {
	return s.String()
}

func (s *CreateAgentFileDownloadHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *CreateAgentFileDownloadHeaders) GetIdempotencyKey() *string {
	return s.IdempotencyKey
}

func (s *CreateAgentFileDownloadHeaders) SetCommonHeaders(v map[string]*string) *CreateAgentFileDownloadHeaders {
	s.CommonHeaders = v
	return s
}

func (s *CreateAgentFileDownloadHeaders) SetIdempotencyKey(v string) *CreateAgentFileDownloadHeaders {
	s.IdempotencyKey = &v
	return s
}

func (s *CreateAgentFileDownloadHeaders) Validate() error {
	return dara.Validate(s)
}
