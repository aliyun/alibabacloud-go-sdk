// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchUnbindDevicesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBatchUnbindDevicesParams(v []*BatchUnbindDevicesRequestBatchUnbindDevicesParams) *BatchUnbindDevicesRequest
	GetBatchUnbindDevicesParams() []*BatchUnbindDevicesRequestBatchUnbindDevicesParams
}

type BatchUnbindDevicesRequest struct {
	// The user information.
	BatchUnbindDevicesParams []*BatchUnbindDevicesRequestBatchUnbindDevicesParams `json:"BatchUnbindDevicesParams,omitempty" xml:"BatchUnbindDevicesParams,omitempty" type:"Repeated"`
}

func (s BatchUnbindDevicesRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchUnbindDevicesRequest) GoString() string {
	return s.String()
}

func (s *BatchUnbindDevicesRequest) GetBatchUnbindDevicesParams() []*BatchUnbindDevicesRequestBatchUnbindDevicesParams {
	return s.BatchUnbindDevicesParams
}

func (s *BatchUnbindDevicesRequest) SetBatchUnbindDevicesParams(v []*BatchUnbindDevicesRequestBatchUnbindDevicesParams) *BatchUnbindDevicesRequest {
	s.BatchUnbindDevicesParams = v
	return s
}

func (s *BatchUnbindDevicesRequest) Validate() error {
	if s.BatchUnbindDevicesParams != nil {
		for _, item := range s.BatchUnbindDevicesParams {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type BatchUnbindDevicesRequestBatchUnbindDevicesParams struct {
	// The language identifier.
	//
	// example:
	//
	// zh-CN
	AcceptLanguage *string `json:"AcceptLanguage,omitempty" xml:"AcceptLanguage,omitempty"`
	// The AD domain.
	//
	// example:
	//
	// ad.example.com
	AdDomain *string `json:"AdDomain,omitempty" xml:"AdDomain,omitempty"`
	// The directory ID.
	//
	// example:
	//
	// d-83k2example
	DirectoryId *string `json:"DirectoryId,omitempty" xml:"DirectoryId,omitempty"`
	// The user ID.
	//
	// example:
	//
	// user-001
	EndUserId *string `json:"EndUserId,omitempty" xml:"EndUserId,omitempty"`
	// The user type.
	//
	// example:
	//
	// SIMPLE
	UserType *string `json:"UserType,omitempty" xml:"UserType,omitempty"`
}

func (s BatchUnbindDevicesRequestBatchUnbindDevicesParams) String() string {
	return dara.Prettify(s)
}

func (s BatchUnbindDevicesRequestBatchUnbindDevicesParams) GoString() string {
	return s.String()
}

func (s *BatchUnbindDevicesRequestBatchUnbindDevicesParams) GetAcceptLanguage() *string {
	return s.AcceptLanguage
}

func (s *BatchUnbindDevicesRequestBatchUnbindDevicesParams) GetAdDomain() *string {
	return s.AdDomain
}

func (s *BatchUnbindDevicesRequestBatchUnbindDevicesParams) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *BatchUnbindDevicesRequestBatchUnbindDevicesParams) GetEndUserId() *string {
	return s.EndUserId
}

func (s *BatchUnbindDevicesRequestBatchUnbindDevicesParams) GetUserType() *string {
	return s.UserType
}

func (s *BatchUnbindDevicesRequestBatchUnbindDevicesParams) SetAcceptLanguage(v string) *BatchUnbindDevicesRequestBatchUnbindDevicesParams {
	s.AcceptLanguage = &v
	return s
}

func (s *BatchUnbindDevicesRequestBatchUnbindDevicesParams) SetAdDomain(v string) *BatchUnbindDevicesRequestBatchUnbindDevicesParams {
	s.AdDomain = &v
	return s
}

func (s *BatchUnbindDevicesRequestBatchUnbindDevicesParams) SetDirectoryId(v string) *BatchUnbindDevicesRequestBatchUnbindDevicesParams {
	s.DirectoryId = &v
	return s
}

func (s *BatchUnbindDevicesRequestBatchUnbindDevicesParams) SetEndUserId(v string) *BatchUnbindDevicesRequestBatchUnbindDevicesParams {
	s.EndUserId = &v
	return s
}

func (s *BatchUnbindDevicesRequestBatchUnbindDevicesParams) SetUserType(v string) *BatchUnbindDevicesRequestBatchUnbindDevicesParams {
	s.UserType = &v
	return s
}

func (s *BatchUnbindDevicesRequestBatchUnbindDevicesParams) Validate() error {
	return dara.Validate(s)
}
