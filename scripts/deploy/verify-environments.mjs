import { execFileSync } from 'node:child_process';

function readGitHub(path) {
  return JSON.parse(execFileSync('gh', ['api', path], { encoding: 'utf8' }));
}

for (const environment of ['staging', 'production']) {
  const path = `repos/tojoryohei/kippu-navi/environments/${environment}`;
  const policy = readGitHub(path).deployment_branch_policy;
  if (!policy?.custom_branch_policies || policy.protected_branches) {
    throw new Error(`${environment} で公開元ブランチの個別指定が無効です`);
  }

  const { total_count, branch_policies: rules } = readGitHub(`${path}/deployment-branch-policies`);
  if (total_count !== 1 || rules[0]?.type !== 'branch' || rules[0].name !== 'main') {
    throw new Error(`${environment} の公開元を main ブランチだけに限定してください`);
  }
  console.log(`${environment} の公開元は main ブランチだけです`);
}
