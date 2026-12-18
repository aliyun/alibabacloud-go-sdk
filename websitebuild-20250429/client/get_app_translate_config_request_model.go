// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAppTranslateConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *GetAppTranslateConfigRequest
	GetBizId() *string
}

type GetAppTranslateConfigRequest struct {
	// The business ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// WS20250731233102000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
}

func (s GetAppTranslateConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAppTranslateConfigRequest) GoString() string {
	return s.String()
}

func (s *GetAppTranslateConfigRequest) GetBizId() *string {
	return s.BizId
}

func (s *GetAppTranslateConfigRequest) SetBizId(v string) *GetAppTranslateConfigRequest {
	s.BizId = &v
	return s
}

func (s *GetAppTranslateConfigRequest) Validate() error {
	return dara.Validate(s)
}
