package rollback

import (
	"fmt"
	"os/exec"
	"time"
)

func Execute() error {
	fmt.Println("[ROLLBACK] Scaling down candidate deployment...")

	cmd := exec.Command("kubectl", "scale", "deployment", "app-candidate", "--replicas=0", "-n", "shadowdeploy")
	output, err := cmd.CombinedOutput()

	if err != nil {
		return fmt.Errorf("rollback failed: %v, output: %s", err, output)
	}

	fmt.Println("[ROLLBACK] Candidate scaled to 0 replicas")
	fmt.Printf("[ROLLBACK] Timestamp: %s\n", time.Now().Format(time.RFC3339))
	return nil
}

func IsRolledBack() bool {
	cmd := exec.Command("kubectl", "get", "deployment", "app-candidate", "-n", "shadowdeploy", "-o", "jsonpath={.spec.replicas}")
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return string(output) == "0"
}