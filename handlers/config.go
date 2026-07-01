package handlers

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/gofiber/fiber/v3"
)

func HandleKubeconfig(c fiber.Ctx) error {
	body := c.Body()
	if len(body) == 0 {
		return c.Status(400).SendString("empty body")
	}
	if err := os.MkdirAll(filepath.Dir(KubeconfigPath), 0755); err != nil {
		return c.Status(500).SendString(err.Error())
	}
	if err := os.WriteFile(KubeconfigPath, body, 0600); err != nil {
		return c.Status(500).SendString(err.Error())
	}
	return c.SendString(fmt.Sprintf("kubeconfig written (%d bytes)", len(body)))
}

func HandleGitlabToken(c fiber.Ctx) error {
	var v struct {
		Token string `json:"token"`
	}
	if err := c.Bind().Body(&v); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "bad request"})
	}
	if v.Token == "" {
		return c.Status(400).JSON(fiber.Map{"error": "empty token"})
	}
	if err := os.WriteFile(GitlabTokenPath, []byte(v.Token), 0600); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	host := os.Getenv("GITLAB_HOST")
	if host == "" {
		host = "gitlab.com"
	}
	exec.Command("git", "config", "--global",
		"url.https://gitlab-ci-token:"+v.Token+"@"+host+"/.insteadOf",
		"https://"+host+"/").Run()

	return c.JSON(fiber.Map{"ok": true, "msg": "GitLab token saved"})
}

func HandleGitConfig(c fiber.Ctx) error {
	var v struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := c.Bind().Body(&v); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "bad request"})
	}
	if v.Name != "" {
		exec.Command("git", "config", "--global", "user.name", v.Name).Run()
	}
	if v.Email != "" {
		exec.Command("git", "config", "--global", "user.email", v.Email).Run()
	}
	return c.JSON(fiber.Map{"ok": true, "msg": "Git config updated"})
}

func HandleAWSCredentials(c fiber.Ctx) error {
	var v struct {
		Key    string `json:"key"`
		Secret string `json:"secret"`
		Region string `json:"region"`
	}
	if err := c.Bind().Body(&v); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "bad request"})
	}
	awsDir := filepath.Join(os.Getenv("HOME"), ".aws")
	if err := os.MkdirAll(awsDir, 0755); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	creds := "[default]\n"
	if v.Key != "" {
		creds += "aws_access_key_id = " + v.Key + "\n"
	}
	if v.Secret != "" {
		creds += "aws_secret_access_key = " + v.Secret + "\n"
	}
	if err := os.WriteFile(filepath.Join(awsDir, "credentials"), []byte(creds), 0600); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if v.Region != "" {
		cfg := "[default]\nregion = " + v.Region + "\n"
		os.WriteFile(filepath.Join(awsDir, "config"), []byte(cfg), 0644)
	}
	return c.JSON(fiber.Map{"ok": true, "msg": "AWS credentials saved"})
}
