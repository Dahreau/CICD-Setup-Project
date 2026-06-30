pipeline {
    agent any
    tools {
        go 'go-tool'
    }
    stages {
        stage('Test and Coverage') {
            steps {
                sh 'go test -coverprofile=coverage.out ./...'
            }
        }
        stage('SonarQube Analysis') {
            steps {
                withSonarQubeEnv('sonarqube') {
                    script {
                        def scannerHome = tool 'sonar-scanner'
                        sh "${scannerHome}/bin/sonar-scanner"
                    }
                }
            }
        }
    }
}