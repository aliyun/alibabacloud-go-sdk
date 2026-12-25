// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDownloadControlMatchExpression interface {
	dara.Model
	String() string
	GoString() string
	SetConditions(v []*DownloadControlMatchExpressionCondition) *DownloadControlMatchExpression
	GetConditions() []*DownloadControlMatchExpressionCondition
	SetFormula(v string) *DownloadControlMatchExpression
	GetFormula() *string
}

type DownloadControlMatchExpression struct {
	Conditions []*DownloadControlMatchExpressionCondition `json:"Conditions,omitempty" xml:"Conditions,omitempty" type:"Repeated"`
	Formula    *string                                    `json:"Formula,omitempty" xml:"Formula,omitempty"`
}

func (s DownloadControlMatchExpression) String() string {
	return dara.Prettify(s)
}

func (s DownloadControlMatchExpression) GoString() string {
	return s.String()
}

func (s *DownloadControlMatchExpression) GetConditions() []*DownloadControlMatchExpressionCondition {
	return s.Conditions
}

func (s *DownloadControlMatchExpression) GetFormula() *string {
	return s.Formula
}

func (s *DownloadControlMatchExpression) SetConditions(v []*DownloadControlMatchExpressionCondition) *DownloadControlMatchExpression {
	s.Conditions = v
	return s
}

func (s *DownloadControlMatchExpression) SetFormula(v string) *DownloadControlMatchExpression {
	s.Formula = &v
	return s
}

func (s *DownloadControlMatchExpression) Validate() error {
	if s.Conditions != nil {
		for _, item := range s.Conditions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
