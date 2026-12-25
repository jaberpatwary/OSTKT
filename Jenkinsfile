pipeline {
    agent any

    parameters {
        booleanParam(
            name: 'DEPLOY_TO_RENDER',
            defaultValue: false,
            description: 'Optional: deploy to Render after all CI stages pass. Requires the render-deploy-hook credential.'
        )
    }

    options {
        disableConcurrentBuilds()
        buildDiscarder(logRotator(numToKeepStr: '20'))
    }

    environment {
        GOFLAGS = '-mod=readonly'
        CGO_ENABLED = '0'
    }

    stages {
        stage('Check toolchain') {
            steps {
                sh 'go version'
            }
        }

        stage('Validate operations scripts') {
            steps {
                sh 'for script in scripts/backup.sh scripts/restore.sh scripts/verify-backup.sh; do sh -n "$script" || exit 1; done'
            }
        }

        stage('Test') {
            steps {
                sh 'go test ./...'
            }
        }

        stage('Vet') {
            steps {
                sh 'go vet ./...'
            }
        }

        stage('Build UI') {
            steps {
                sh 'node --version && npm --version'
                sh 'node --check scripts/preflight-production.mjs'
                sh 'npm ci --no-audit --no-fund'
                sh 'npm audit --audit-level=high'
                sh 'npm run build:ui'
            }
        }

        stage('Build Linux artifact') {
            steps {
                sh '''
                    mkdir -p dist
                    GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/auto-ticket-system .
                '''
                archiveArtifacts artifacts: 'dist/auto-ticket-system, static/**', fingerprint: true
            }
        }

        stage('Deploy to Render') {
            when {
                allOf {
                    expression {
                        params.DEPLOY_TO_RENDER && (env.BRANCH_NAME == 'main' || env.GIT_BRANCH == 'main' || env.GIT_BRANCH == 'origin/main')
                    }
                }
            }
            steps {
                withCredentials([string(credentialsId: 'render-deploy-hook', variable: 'RENDER_DEPLOY_HOOK')]) {
                    sh '''
                        test -n "$RENDER_DEPLOY_HOOK"
                        printf 'url = "%s"\nrequest = "POST"\n' "$RENDER_DEPLOY_HOOK" | curl --config - --fail --silent --show-error --output /dev/null
                    '''
                }
            }
        }
    }

    post {
        always {
            deleteDir()
        }
    }
}
