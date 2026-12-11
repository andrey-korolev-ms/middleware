```mermaid
C4Context
    title System Context — GitLab → Mattermost Bridge

    Person(devops, "DevOps / разработчик", "Настраивает webhook'и в GitLab и env-переменные сервиса")

    System(bridge, "GitLab → Mattermost Bridge", "Принимает вебхуки GitLab, преобразует их в человекочитаемые сообщения и отправляет в Mattermost")

    System_Ext(gitlab, "GitLab", "Источник событий: push, merge request, issue, pipeline, job, note, wiki")
    System_Ext(mattermost, "Mattermost", "Мессенджер, принимает сообщения через Incoming Webhook")

    Rel(devops, gitlab, "Настраивает webhook", "UI / API")
    Rel(devops, bridge, "Задаёт env, деплой", "PORT, GITLAB_SECRET_TOKEN, MATTERMOST_*")
    Rel(gitlab, bridge, "POST /webhook", "HTTPS, JSON, X-Gitlab-Token")
    Rel(bridge, mattermost, "POST incoming webhook", "HTTPS, JSON")

    UpdateLayoutConfig($c4ShapeInRow="3", $c4BoundaryInRow="1")
    UpdateRelStyle(devops, gitlab, $offsetX="-50", $offsetY="200")
    UpdateRelStyle(devops, bridge, $offsetX="-100", $offsetY="70")
    UpdateRelStyle(gitlab, bridge, $offsetX="-100", $offsetY="-30")
    UpdateRelStyle(bridge, mattermost, $offsetX="10", $offsetY="20")
```