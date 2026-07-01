package remote

import (
	"context"
	"strings"

	"github.com/pablodz/methys/internal/tools"
)

type AWSCLITool struct{}

func (a *AWSCLITool) Name() string { return "aws_cli" }
func (a *AWSCLITool) Description() string {
	return `Execute AWS CLI commands. Use for any AWS infrastructure tasks.
Examples: ec2 describe-instances, s3 ls, cloudwatch describe-alarms, eks describe-cluster`
}
func (a *AWSCLITool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"service": map[string]any{
				"type":        "string",
				"description": "AWS service (ec2, s3, eks, cloudwatch, lambda, rds, etc.)",
			},
			"operation": map[string]any{
				"type":        "string",
				"description": "AWS CLI operation (describe-instances, list-buckets, etc.)",
			},
			"flags": map[string]any{
				"type":        "string",
				"description": "Additional flags (e.g., '--region us-east-1 --output json')",
			},
		},
		"required": []string{"service", "operation"},
	}
}
func (a *AWSCLITool) Run(ctx context.Context, args map[string]any) (string, error) {
	service, _ := args["service"].(string)
	op, _ := args["operation"].(string)
	flags, _ := args["flags"].(string)

	cmdArgs := []string{service, op}
	if flags != "" {
		cmdArgs = append(cmdArgs, strings.Fields(flags)...)
	}

	return tools.RunCLI(ctx, "aws", cmdArgs...)
}
