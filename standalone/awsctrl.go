package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/joho/godotenv"

	"ec2viewer/model"
)

// exeDir returns the directory containing the running executable,
// resolving symlinks in case the app was launched via a symlink
// (e.g. a Desktop shortcut). Falls back to "." on error.
func exeDir() string {
	exePath, err := os.Executable()
	if err != nil {
		return "."
	}
	if resolved, err := filepath.EvalSymlinks(exePath); err == nil {
		exePath = resolved
	}
	return filepath.Dir(exePath)
}

// envFilePath determines the search path for the .env file.
// It prefers .env in the current directory if present, otherwise it
// looks in the directory where the executable itself resides
// (resolving symlinks in case the app was launched via a symlink).
func envFilePath() string {
	if _, err := os.Stat(".env"); err == nil {
		return ".env"
	}
	return filepath.Join(exeDir(), ".env")
}

// loadEnv loads settings from the .env file
func loadEnv(path string) error {
	if err := godotenv.Load(path); err != nil {
		return err
	}
	awsctrlPath = os.Getenv("AWSCTRL_PATH")
	return nil
}

// checkConfig loads .env and verifies AWSCTRL_PATH points to an executable.
// Errors include setup instructions since they are shown directly to the user.
func checkConfig() error {
	path := envFilePath()
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("Configuration file .env was not found.\n\n%s", envHelp())
	}
	if err := loadEnv(path); err != nil {
		return fmt.Errorf("Failed to load %s: %v\n\n%s", path, err, envHelp())
	}
	if awsctrlPath == "" {
		return fmt.Errorf("AWSCTRL_PATH is not set in %s.\n\n%s", path, envHelp())
	}
	if _, err := exec.LookPath(awsctrlPath); err != nil {
		return fmt.Errorf("awsctrl executable not found:\n  AWSCTRL_PATH=%s\n\n%s", awsctrlPath, envHelp())
	}
	return nil
}

// envHelp describes where .env goes and what it must contain.
func envHelp() string {
	example := "/path/to/awsctrl"
	if runtime.GOOS == "windows" {
		example = `C:\path\to\awsctrl.exe`
	}
	return fmt.Sprintf("Create a file named .env in:\n  %s\n\n"+
		"with the following content:\n  AWSCTRL_PATH=%s\n\n"+
		"Parameters:\n  AWSCTRL_PATH (required): full path to the awsctrl executable.",
		exeDir(), example)
}

func executeAwsCtrl(profile string) (string, error) {
	cmd := exec.Command(awsctrlPath, "-profile", profile)
	setHideWindow(cmd)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%v\n%s", err, string(out))
	}
	return string(out), nil
}

func executeAwsCtrlAction(profile, action, instanceID string) error {
	cmd := exec.Command(awsctrlPath, "-profile", profile, "-c", action, "-t", "EC2", "-i", instanceID)
	setHideWindow(cmd)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v\n%s", err, string(out))
	}
	return nil
}

// executeAwsCtrlCost runs the "cost" subcommand of awsctrl for the given profile and date range
func executeAwsCtrlCost(profile, start, end string) (string, error) {
	cmd := exec.Command(awsctrlPath, "-profile", profile, "-c", "cost", "-start", start, "-end", end)
	setHideWindow(cmd)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%v\n%s", err, string(out))
	}
	return string(out), nil
}

// executeAwsCtrlDetail runs the "detail" subcommand of awsctrl to fetch
// VPC/Subnet/SecurityGroup/Tag information for a single EC2 instance.
func executeAwsCtrlDetail(profile, instanceID string) (string, error) {
	cmd := exec.Command(awsctrlPath, "-profile", profile, "-c", "detail", "-t", "EC2", "-i", instanceID)
	setHideWindow(cmd)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%v\n%s", err, string(out))
	}
	return string(out), nil
}

// executeAwsCtrlBatch runs "describe -t Batch". With an empty jobQueue it
// lists compute environments and job queues; otherwise the jobs in jobQueue.
func executeAwsCtrlBatch(profile, jobQueue string) (string, error) {
	args := []string{"-profile", profile, "-c", "describe", "-t", "Batch"}
	if jobQueue != "" {
		args = append(args, "-n", jobQueue)
	}
	cmd := exec.Command(awsctrlPath, args...)
	setHideWindow(cmd)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%v\n%s", err, string(out))
	}
	return string(out), nil
}

// executeAwsCtrlCfn runs the "cfn" subcommand of awsctrl, which generates a
// CloudFormation template for the given instances and writes it to outPath.
func executeAwsCtrlCfn(profile string, instanceIDs []string, related bool, outPath string) (string, error) {
	cmd := exec.Command(awsctrlPath, "-profile", profile, "-c", "cfn", "-t", "EC2",
		"-i", strings.Join(instanceIDs, ","), "-o", outPath, fmt.Sprintf("-related=%t", related))
	setHideWindow(cmd)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("%v\n%s", err, string(out))
	}
	return string(out), nil
}

// runAwsCtrl runs awsctrl with the given arguments and returns its output.
// On failure the error includes the output (awsctrl prints "Error: ...").
func runAwsCtrl(args ...string) (string, error) {
	cmd := exec.Command(awsctrlPath, args...)
	setHideWindow(cmd)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("%v\n%s", err, string(out))
	}
	return string(out), nil
}

// executeAwsCtrlSubnets runs "describe -t Subnet" (all subnets if vpcID is empty).
func executeAwsCtrlSubnets(profile, vpcID string) (string, error) {
	args := []string{"-profile", profile, "-c", "describe", "-t", "Subnet"}
	if vpcID != "" {
		args = append(args, "-vpc", vpcID)
	}
	return runAwsCtrl(args...)
}

// executeAwsCtrlSGList lists the security groups of a VPC.
func executeAwsCtrlSGList(profile, vpcID string) (string, error) {
	return runAwsCtrl("-profile", profile, "-c", "sglist", "-vpc", vpcID)
}

// executeAwsCtrlSGRules prints the rules of a security group.
func executeAwsCtrlSGRules(profile, groupID string) (string, error) {
	return runAwsCtrl("-profile", profile, "-c", "sgrules", "-g", groupID)
}

// executeAwsCtrlSGRule adds (op "sgadd") or deletes (op "sgdel") an IPv4 CIDR rule.
func executeAwsCtrlSGRule(profile, op, groupID string, r model.SGRule) (string, error) {
	args := []string{"-profile", profile, "-c", op, "-g", groupID,
		"-dir", r.Direction, "-proto", r.Protocol,
		"-from", r.FromPort, "-to", r.ToPort, "-cidr", r.Cidr}
	if op == "sgadd" && r.Description != "" {
		args = append(args, "-desc", r.Description)
	}
	return runAwsCtrl(args...)
}

// executeAwsCtrlSGCreate creates a security group in a VPC.
func executeAwsCtrlSGCreate(profile, vpcID, name, description string) (string, error) {
	args := []string{"-profile", profile, "-c", "sgcreate", "-vpc", vpcID, "-n", name}
	if description != "" {
		args = append(args, "-desc", description)
	}
	return runAwsCtrl(args...)
}

// executeAwsCtrlSGDelete deletes a security group.
func executeAwsCtrlSGDelete(profile, groupID string) (string, error) {
	return runAwsCtrl("-profile", profile, "-c", "sgdelete", "-g", groupID)
}

// executeAwsCtrlSetSG replaces the security groups attached to an instance.
func executeAwsCtrlSetSG(profile, instanceID string, groupIDs []string) (string, error) {
	return runAwsCtrl("-profile", profile, "-c", "setsg", "-t", "EC2", "-i", instanceID, "-g", strings.Join(groupIDs, ","))
}

// s3ObjectLimit caps how many objects the S3 tab lists, so a huge bucket
// does not block the UI; narrow the list with a prefix instead.
const s3ObjectLimit = 1000

// executeAwsCtrlS3Buckets runs "describe -t S3", which lists all buckets.
func executeAwsCtrlS3Buckets(profile string) (string, error) {
	return runAwsCtrl("-profile", profile, "-c", "describe", "-t", "S3")
}

// executeAwsCtrlS3Objects runs "describe -t S3 -b <bucket>", listing at most
// s3ObjectLimit objects whose keys start with prefix.
func executeAwsCtrlS3Objects(profile, bucket, prefix string) (string, error) {
	args := []string{"-profile", profile, "-c", "describe", "-t", "S3", "-b", bucket,
		"-max", strconv.Itoa(s3ObjectLimit)}
	if prefix != "" {
		args = append(args, "-prefix", prefix)
	}
	return runAwsCtrl(args...)
}
