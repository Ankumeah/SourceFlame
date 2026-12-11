This file conatins info about all the files in this dir


These files contain specific commands to use this project.
I would reccamend rather then directly running these scripts,
read them and adjust them a bit so that you fully understand the project.
Also do make sure to read `../routes.md`
(Side note: if you are a reviewer, please do message me if you find anything
confusing, Im Ankumeah on slack)

> [!NOTE]
> You need to set the HOST end var as the url to where the server is running.
If using default settings, simpally setting it to `localhost:8000` will do the job


| File              | What it does |
|-|-|
| clone_repos.sh    | Clones a repo (has to be created first)                                             |
| delete_acc.sh     | Deletes a user                                                                      |
| delete_repos.sh   | Deletes a repo                                                                      |
| get_blob_repos.sh | Gets the contents of a file from a repo                                             |
| get_log_repos.sh  | Gets the git log of a repo                                                          |
| get_pr.sh         | Gets the info about a PR                                                            |
| get_refs_repos.sh | Gets the refs of a repo (basically the branches and tags)                           |
| get_tree_repos.sh | Gets the tree of a repo (basically lists the files)                                 |
| info_repos.sh     | Gets the refs of a repo but for a git client (this is needed for git push and pull) |
| ping.sh           | Basic ping, just returns `PONG`                                                     |
| post_acc.sh       | Creates a user                                                                      |
| post_pr.sh        | Creates a PR                                                                        |
| post_repos.sh     | Creates a repo                                                                      |
| push_repos.sh     | Pushes to a repo                                                                    |

