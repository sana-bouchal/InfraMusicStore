# 1. On part d'une image officielle de Go (légère : alpine)
FROM golang:alpine

# 2. On crée un dossier de travail à l'intérieur du conteneur
WORKDIR /app

# 3. On copie les fichiers de dépendances (go.mod et go.sum)
COPY go.mod go.sum ./

# 4. On télécharge les librairies (Fiber, MySQL driver...)
RUN go mod download

# 5. On copie tout le reste du code (main.go, etc.)
COPY . .

# 6. On compile l'application pour créer un exécutable nommé "main"
RUN go build -o main .

# 7. On dit à Docker que l'application écoute sur le port 4000
EXPOSE 4000

# 8. La commande pour lancer l'application quand le conteneur démarre
CMD ["./main"]