# Git Merge Conflict Resolution Log

## Exact Commands Used

```bash

developer@root:~/Documents/git-pratice$ git checkout main
Switched to branch 'main'
Your branch is ahead of 'origin/main' by 5 commits.
  (use "git push" to publish your local commits)
developer@root:~/Documents/git-pratice$ echo "App Title : Version 1.0" > app.txt
developer@root:~/Documents/git-pratice$ git add app.txt
developer@root:~/Documents/git-pratice$ git commit -m "add initial app.txt"
[main cf913c8] add initial app.txt
 1 file changed, 1 insertion(+)
 create mode 100644 app.txt
developer@root:~/Documents/git-pratice$ git checkout -b feature/title-alpha
Switched to a new branch 'feature/title-alpha'
developer@root:~/Documents/git-pratice$ echo "App Title : Alpha Release " > app.txt
developer@root:~/Documents/git-pratice$ cat app.txt
App Title : Alpha Release
developer@root:~/Documents/git-pratice$ git add app.txt
developer@root:~/Documents/git-pratice$ git commit -m "Update title to Alpha Relase"
[feature/title-alpha 0ba35f9] Update title to Alpha Relase
 1 file changed, 1 insertion(+), 1 deletion(-)
developer@root:~/Documents/git-pratice$ git checkout main
Switched to branch 'main'
Your branch is ahead of 'origin/main' by 6 commits.
  (use "git push" to publish your local commits)
developer@root:~/Documents/git-pratice$ git checkout -b feat
feat/add-readme-badges   feat/status-review
feat/status-approved     feature/title-alpha
developer@root:~/Documents/git-pratice$ git checkout -b feature/title-beta
Switched to a new branch 'feature/title-beta'
developer@root:~/Documents/git-pratice$ echo "App Title :Beta Release " > app.txt
developer@root:~/Documents/git-pratice$ git add app.txt
developer@root:~/Documents/git-pratice$ git commit -m "Update title to Beta Release "
[feature/title-beta 7bb0f7a] Update title to Beta Release
 1 file changed, 1 insertion(+), 1 deletion(-)
developer@root:~/Documents/git-pratice$ git merge feature/title-alpha
Auto-merging app.txt
CONFLICT (content): Merge conflict in app.txt
Automatic merge failed; fix conflicts and then commit the result.
developer@root:~/Documents/git-pratice$ code .
developer@root:~/Documents/git-pratice$ echo " App Title: Alpha & Beta Combined Release " > app.txt
developer@root:~/Documents/git-pratice$ git add app.txt
developer@root:~/Documents/git-pratice$ git commit -m "Resolve merge conflict between title-alpha and title-beta"
[feature/title-beta 5615609] Resolve merge conflict between title-alpha and title-beta
```

## Conflict Output & Resolution

When running `git merge feature/title-alpha`, Git reported:

```text
Auto-merging app.txt
CONFLICT (content): Merge conflict in app.txt
Automatic merge failed; fix conflicts and then commit the result.
```

Conflict markers inside `app.txt`:

```text
<<<<<<< HEAD
App Title: Beta Release
=======
App Title: Alpha Release
>>>>>>> feature/title-alpha
```

Final resolved `app.txt`:

```text
App Title: Alpha & Beta Combined Release
```
