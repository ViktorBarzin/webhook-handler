package main

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	kubernetesBaseURI = "https://kubernetes:6443"
	tokenPath         = "/var/run/secrets/kubernetes.io/serviceaccount/token"
)

var (
	webhookSecret string = os.Getenv(dockerSecretEnvironmentVar)
)

// try: cat /var/run/secrets/kubernetes.io/serviceaccount/token
func authToken() string {
	f, err := ioutil.ReadFile(tokenPath)
	if err != nil {
		panic(fmt.Sprintf("cannot read token file %s", tokenPath))
	}
	return string(f)
}

func k8sClient() *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}
}

func k8sPatch(url, body string) error {
	req, err := http.NewRequest("PATCH", url, bytes.NewBuffer([]byte(body)))
	if err != nil {
		return fmt.Errorf("error building request: %v", err)
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", authToken()))
	req.Header.Set("Accept", "application/json, */*")
	req.Header.Set("Content-Type", "application/strategic-merge-patch+json")

	log.Printf("DEBUG:sending request: %v", req)
	resp, err := k8sClient().Do(req)
	log.Printf("DEBUG:request response: %v", resp)
	if err != nil {
		return fmt.Errorf("error sending request: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body := new(strings.Builder)
		_, _ = io.Copy(body, resp.Body)
		return fmt.Errorf("error interacting with k8s API: %s", body.String())
	}
	return nil
}

// deploy restarts a deployment by patching the restartedAt annotation
func deploy(namespace, deployment string) error {
	return k8sPatch(kubernetesDeploymentEndpoint(namespace, deployment), patchRestart())
}

// deployWithImage sets a specific container image on a deployment
func deployWithImage(namespace, deployment, container, image string) error {
	patch := fmt.Sprintf(`{
    "spec": {
        "template": {
            "spec": {
                "containers": [{
                    "name": "%s",
                    "image": "%s"
                }]
            }
        }
    }
}`, container, image)
	return k8sPatch(kubernetesDeploymentEndpoint(namespace, deployment), patch)
}

func patchRestart() string {
	now := fmt.Sprint(time.Now().Format(time.RFC3339))
	return fmt.Sprintf(`{
    "spec": {
        "template": {
            "metadata": {
                "annotations": {
                    "kubectl.kubernetes.io/restartedAt": "%s"
                }
            }
        }
    }
}`, now)
}

func kubernetesDeploymentEndpoint(namespace, deployment string) string {
	return fmt.Sprintf("%s/apis/apps/v1/namespaces/%s/deployments/%s", kubernetesBaseURI, namespace, deployment)
}
