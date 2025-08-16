package extractmanager

import (
	"context"
	"encoding/json"
	"fmt"
	"foundation/dbutil"
	"foundation/general"
	"foundation/redisutil/logicatch"
	pb "proto/platform/go"
)

// QuoteRuleList implements platform_proto.LogicAdminExtractManagementServer.
func (Server) QuoteRuleList(context.Context, *pb.LogicEmptyReq) (*pb.AdminQuoteRuleListResp, error) {
	resp := &pb.AdminQuoteRuleListResp{
		Items: make([]*pb.AdminQuoteRuleListResp_QuoteRule, 0),
	}

	var extractQuoteRules []general.ExtractQuoteRule
	if err := dbutil.DB.Find(&extractQuoteRules).Error; err != nil {
		return nil, err
	}

	for _, rule := range extractQuoteRules {
		var quoteRules []general.QuoteRuleJSON
		if err := json.Unmarshal(rule.Rule, &quoteRules); err != nil {
			return nil, err
		}

		var quoteRuleContent []*pb.QuoteRuleContent
		for _, quoteRule := range quoteRules {
			quoteRuleContent = append(quoteRuleContent, &pb.QuoteRuleContent{
				Field:     pb.QuoteRuleField(pb.QuoteRuleField_value[quoteRule.Field]),
				Condition: quoteRule.Condition,
				Value:     quoteRule.Value,
			})
		}
		resp.Items = append(resp.Items, &pb.AdminQuoteRuleListResp_QuoteRule{
			Id:   int32(rule.ID),
			Rule: quoteRuleContent,
		})
	}

	condition, err := logicatch.GetMatchCondition()
	if err != nil {
		return nil, err
	}
	resp.Condition = condition

	return resp, nil
}

// QuoteRuleCreate implements platform_proto.LogicAdminExtractManagementServer.
func (Server) QuoteRuleCreate(_ context.Context, req *pb.LogicAdminQuoteRuleCreateReq) (*pb.Empty, error) {
	quoteRuleJson, err := getQuoteRuleJson(req.Req.Rule)
	if err != nil {
		return nil, err
	}

	if err := dbutil.DB.Create(&general.ExtractQuoteRule{
		Rule: quoteRuleJson,
	}).Error; err != nil {
		return nil, err
	}

	return &pb.Empty{}, nil
}

// QuoteRuleChange implements platform_proto.LogicAdminExtractManagementServer.
func (Server) QuoteRuleChange(_ context.Context, req *pb.LogicAdminQuoteRuleChangeReq) (*pb.Empty, error) {
	if req.Req.Id == 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing id value: %v", req.Req),
			},
		}, nil
	}

	quoteRuleJson, err := getQuoteRuleJson(req.Req.Rule)
	if err != nil {
		return nil, err
	}

	if err := dbutil.DB.Model(general.ExtractQuoteRule{}).
		Where("id = ?", req.Req.Id).
		Update("rule", quoteRuleJson).Error; err != nil {
		return nil, err
	}

	return &pb.Empty{}, nil
}

// QuoteRuleDelete implements platform_proto.LogicAdminExtractManagementServer.
func (Server) QuoteRuleDelete(_ context.Context, req *pb.LogicIdReq) (*pb.Empty, error) {
	result := dbutil.DB.Where("id = ?", req.Req.Id).Delete(&general.ExtractQuoteRule{})
	if result.Error != nil {
		return nil, result.Error
	}

	if result.RowsAffected == 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_ID_NOT_EXIST,
				ErrorMessage: "extract quote rule id not found",
			},
		}, nil
	}

	return &pb.Empty{}, nil
}

// MatchConditionChange implements platform_proto.LogicAdminExtractManagementServer.
func (Server) MatchConditionChange(_ context.Context, req *pb.LogicAdminMatchConditionChangeReq) (*pb.Empty, error) {
	if req.Req.Condition == pb.MatchCondition_MATCH_CONDITION_ZERO {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing condition value: %v", req.Req),
			},
		}, nil
	}

	if _, ok := pb.MatchCondition_name[int32(req.Req.Condition)]; !ok {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_BAD_REQUEST,
				ErrorMessage: fmt.Sprintf("invalid match condition value: %d", int32(req.Req.Condition)),
			},
		}, nil
	}

	if err := logicatch.SetMatchCondition(req.Req.Condition); err != nil {
		return nil, err
	}

	return &pb.Empty{}, nil
}

func getQuoteRuleJson(rule []*pb.QuoteRuleContent) ([]byte, error) {
	var quoteRules []general.QuoteRuleJSON
	for _, r := range rule {
		quoteRules = append(quoteRules, general.QuoteRuleJSON{
			Field:     pb.QuoteRuleField_name[int32(r.Field)],
			Condition: r.Condition,
			Value:     r.Value,
		})
	}

	quoteRuleJson, err := json.Marshal(quoteRules)
	if err != nil {
		return nil, err
	}

	return quoteRuleJson, nil
}
