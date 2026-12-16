// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAppDatabaseRecordShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *CreateAppDatabaseRecordShrinkRequest
	GetBizId() *string
	SetClientToken(v string) *CreateAppDatabaseRecordShrinkRequest
	GetClientToken() *string
	SetRecordShrink(v string) *CreateAppDatabaseRecordShrinkRequest
	GetRecordShrink() *string
	SetTable(v string) *CreateAppDatabaseRecordShrinkRequest
	GetTable() *string
}

type CreateAppDatabaseRecordShrinkRequest struct {
	BizId        *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	ClientToken  *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	RecordShrink *string `json:"Record,omitempty" xml:"Record,omitempty"`
	Table        *string `json:"Table,omitempty" xml:"Table,omitempty"`
}

func (s CreateAppDatabaseRecordShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAppDatabaseRecordShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateAppDatabaseRecordShrinkRequest) GetBizId() *string {
	return s.BizId
}

func (s *CreateAppDatabaseRecordShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateAppDatabaseRecordShrinkRequest) GetRecordShrink() *string {
	return s.RecordShrink
}

func (s *CreateAppDatabaseRecordShrinkRequest) GetTable() *string {
	return s.Table
}

func (s *CreateAppDatabaseRecordShrinkRequest) SetBizId(v string) *CreateAppDatabaseRecordShrinkRequest {
	s.BizId = &v
	return s
}

func (s *CreateAppDatabaseRecordShrinkRequest) SetClientToken(v string) *CreateAppDatabaseRecordShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateAppDatabaseRecordShrinkRequest) SetRecordShrink(v string) *CreateAppDatabaseRecordShrinkRequest {
	s.RecordShrink = &v
	return s
}

func (s *CreateAppDatabaseRecordShrinkRequest) SetTable(v string) *CreateAppDatabaseRecordShrinkRequest {
	s.Table = &v
	return s
}

func (s *CreateAppDatabaseRecordShrinkRequest) Validate() error {
	return dara.Validate(s)
}
