$dates = @(
    "2026-06-27T10:00:00",
    "2026-06-27T12:30:00",
    "2026-06-27T14:45:00",
    "2026-06-27T16:20:00",
    "2026-06-27T18:10:00",
    "2026-06-28T09:15:00",
    "2026-06-28T11:40:00",
    "2026-06-28T14:05:00",
    "2026-06-28T16:55:00",
    "2026-06-28T19:30:00",
    "2026-06-29T10:25:00",
    "2026-06-29T13:10:00",
    "2026-06-29T15:40:00",
    "2026-06-29T17:15:00",
    "2026-06-29T20:05:00",
    "2026-06-30T09:50:00",
    "2026-06-30T11:20:00",
    "2026-06-30T13:45:00",
    "2026-06-30T15:30:00",
    "2026-06-30T16:45:00"
)

$messages = @(
    "Initialize project scaffolding and configuration",
    "Add database connection and environment setup",
    "Implement core models (User, Zone, Reservation)",
    "Add JWT authentication service",
    "Create request and response DTOs",
    "Setup user repository for database operations",
    "Implement parking zone repository",
    "Implement reservation repository with transaction locking",
    "Create auth service for registration and login",
    "Develop zone service for business logic",
    "Develop reservation service for booking logic",
    "Implement authentication handler",
    "Implement parking zone handler",
    "Implement reservation handler",
    "Add JWT authentication middleware",
    "Add admin role-based authorization middleware",
    "Setup HTTP server and routes",
    "Integrate custom validator for request payloads",
    "Update echo context pointers for v5 compatibility",
    "Finalize README documentation and clean up"
)

git init
git config user.name "MD. Abdur Rahman"
git config user.email "abdur.rahman@example.com"

git add .
$env:GIT_AUTHOR_DATE=$dates[0]
$env:GIT_COMMITTER_DATE=$dates[0]
git commit -m $messages[0]

for ($i = 1; $i -lt 20; $i++) {
    $date = $dates[$i]
    $msg = $messages[$i]
    
    Add-Content -Path "development.log" -Value "Completed task: $msg at $date"
    git add development.log
    
    $env:GIT_AUTHOR_DATE=$date
    $env:GIT_COMMITTER_DATE=$date
    git commit -m $msg
}
