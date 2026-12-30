// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSaveCodeCommonUseLogRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCodeId(v int64) *SaveCodeCommonUseLogRequest
	GetCodeId() *int64
	SetMemo(v string) *SaveCodeCommonUseLogRequest
	GetMemo() *string
	SetUsedAliyunId(v int64) *SaveCodeCommonUseLogRequest
	GetUsedAliyunId() *int64
	SetUsedScene(v string) *SaveCodeCommonUseLogRequest
	GetUsedScene() *string
	SetUsedTime(v string) *SaveCodeCommonUseLogRequest
	GetUsedTime() *string
}

type SaveCodeCommonUseLogRequest struct {
	// This parameter is required.
	CodeId *int64  `json:"codeId,omitempty" xml:"codeId,omitempty"`
	Memo   *string `json:"memo,omitempty" xml:"memo,omitempty"`
	// This parameter is required.
	UsedAliyunId *int64 `json:"usedAliyunId,omitempty" xml:"usedAliyunId,omitempty"`
	// This parameter is required.
	UsedScene *string `json:"usedScene,omitempty" xml:"usedScene,omitempty"`
	// This parameter is required.
	UsedTime *string `json:"usedTime,omitempty" xml:"usedTime,omitempty"`
}

func (s SaveCodeCommonUseLogRequest) String() string {
	return dara.Prettify(s)
}

func (s SaveCodeCommonUseLogRequest) GoString() string {
	return s.String()
}

func (s *SaveCodeCommonUseLogRequest) GetCodeId() *int64 {
	return s.CodeId
}

func (s *SaveCodeCommonUseLogRequest) GetMemo() *string {
	return s.Memo
}

func (s *SaveCodeCommonUseLogRequest) GetUsedAliyunId() *int64 {
	return s.UsedAliyunId
}

func (s *SaveCodeCommonUseLogRequest) GetUsedScene() *string {
	return s.UsedScene
}

func (s *SaveCodeCommonUseLogRequest) GetUsedTime() *string {
	return s.UsedTime
}

func (s *SaveCodeCommonUseLogRequest) SetCodeId(v int64) *SaveCodeCommonUseLogRequest {
	s.CodeId = &v
	return s
}

func (s *SaveCodeCommonUseLogRequest) SetMemo(v string) *SaveCodeCommonUseLogRequest {
	s.Memo = &v
	return s
}

func (s *SaveCodeCommonUseLogRequest) SetUsedAliyunId(v int64) *SaveCodeCommonUseLogRequest {
	s.UsedAliyunId = &v
	return s
}

func (s *SaveCodeCommonUseLogRequest) SetUsedScene(v string) *SaveCodeCommonUseLogRequest {
	s.UsedScene = &v
	return s
}

func (s *SaveCodeCommonUseLogRequest) SetUsedTime(v string) *SaveCodeCommonUseLogRequest {
	s.UsedTime = &v
	return s
}

func (s *SaveCodeCommonUseLogRequest) Validate() error {
	return dara.Validate(s)
}
