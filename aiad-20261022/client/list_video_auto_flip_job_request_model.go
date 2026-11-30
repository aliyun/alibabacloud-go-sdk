// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVideoAutoFlipJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *ListVideoAutoFlipJobRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListVideoAutoFlipJobRequest
	GetPageSize() *int32
	SetStatus(v string) *ListVideoAutoFlipJobRequest
	GetStatus() *string
	SetYikeLang(v string) *ListVideoAutoFlipJobRequest
	GetYikeLang() *string
}

type ListVideoAutoFlipJobRequest struct {
	// 页码，从 1 开始，省略默认 1，显式 null 不合法。偏移量 (PageNumber-1)*PageSize 不得超过 2147483647。
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// 每页数量，省略默认 20，显式 null 不合法。
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// 按任务状态筛选：CREATED、EXECUTING、FINISHED、FAILED；不区分大小写，忽略首尾空白，不传或空白查询全部。不得含控制字符。为保留后端大小写兼容性，此处不配置平台严格枚举。
	//
	// example:
	//
	// FINISHED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// 可选的展示错误语言，例如 zh-CN、en-US；只影响展示文案，不改变错误码或任务状态。
	//
	// example:
	//
	// zh-CN
	YikeLang *string `json:"YikeLang,omitempty" xml:"YikeLang,omitempty"`
}

func (s ListVideoAutoFlipJobRequest) String() string {
	return dara.Prettify(s)
}

func (s ListVideoAutoFlipJobRequest) GoString() string {
	return s.String()
}

func (s *ListVideoAutoFlipJobRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListVideoAutoFlipJobRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListVideoAutoFlipJobRequest) GetStatus() *string {
	return s.Status
}

func (s *ListVideoAutoFlipJobRequest) GetYikeLang() *string {
	return s.YikeLang
}

func (s *ListVideoAutoFlipJobRequest) SetPageNumber(v int32) *ListVideoAutoFlipJobRequest {
	s.PageNumber = &v
	return s
}

func (s *ListVideoAutoFlipJobRequest) SetPageSize(v int32) *ListVideoAutoFlipJobRequest {
	s.PageSize = &v
	return s
}

func (s *ListVideoAutoFlipJobRequest) SetStatus(v string) *ListVideoAutoFlipJobRequest {
	s.Status = &v
	return s
}

func (s *ListVideoAutoFlipJobRequest) SetYikeLang(v string) *ListVideoAutoFlipJobRequest {
	s.YikeLang = &v
	return s
}

func (s *ListVideoAutoFlipJobRequest) Validate() error {
	return dara.Validate(s)
}
