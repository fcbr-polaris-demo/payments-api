pipeline {
    agent any

    parameters {
        choice(name: 'ASSESSMENT_TYPES', choices: ['SAST,SCA', 'SAST', 'SCA'], description: 'Polaris assessment types')
        choice(name: 'BUILD_STATUS_ON_VIOLATION', choices: ['UNSTABLE', 'FAILURE', 'SUCCESS'], description: 'Build status when a policy is violated')
    }

    options {
        timestamps()
        buildDiscarder(logRotator(numToKeepStr: '20'))
    }

    stages {
        stage('Polaris scan') {
            steps {
                withCredentials([string(credentialsId: 'polaris-token', variable: 'POLARIS_TOKEN')]) {
                    security_scan product: 'polaris',
                        polaris_server_url: 'https://polaris.blackduck.com',
                        polaris_access_token: "${POLARIS_TOKEN}",
                        polaris_application_name: 'FCBR-Integration-Lab',
                        polaris_project_name: 'go-payments-api-jenkins',
                        polaris_branch_name: 'main',
                        polaris_assessment_types: params.ASSESSMENT_TYPES ?: 'SAST,SCA',
                        polaris_test_sast_type: 'SAST_FULL',
                        // Source is uploaded and analyzed in Polaris, so the agent needs no Go toolchain
                        polaris_test_sast_location: 'remote',
                        polaris_test_sca_location: 'remote',
                        polaris_reports_sarif_create: true,
                        polaris_reports_sarif_file_path: 'polaris-results.sarif.json',
                        mark_build_status: params.BUILD_STATUS_ON_VIOLATION ?: 'UNSTABLE'
                }
            }
        }
    }

    post {
        always {
            archiveArtifacts artifacts: 'polaris-results.sarif.json', allowEmptyArchive: true
        }
    }
}
