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
	// The page number. Pages start from 1. Default value: 1. An explicit null value is invalid. The offset, which is calculated by using the formula (PageNumber - 1) × PageSize, cannot exceed 2147483647. Minimum value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Default value: 20. An explicit null value is invalid. Valid values: 1 to 100.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Filters tasks by status. Valid values: CREATED, EXECUTING, FINISHED, and FAILED. The value is case-insensitive, and leading and trailing spaces are ignored. If you do not specify this parameter or leave it empty, all tasks are queried. The value cannot contain control characters and can be up to 32 characters in length.
	//
	// example:
	//
	// FINISHED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The optional language for displaying error messages, such as zh-CN or en-US. This parameter only affects the displayed text and does not change the error code or task status.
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
