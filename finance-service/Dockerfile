#-----------------Build Stage--------------
FROM eclipse-temurin:21-jdk AS build
WORKDIR /workspace

# Leverage Gradle wrapper for consistent builds
COPY gradlew settings.gradle build.gradle ./
COPY gradle ./gradle
RUN chmod +x gradlew

# Copy sources and build
COPY src ./src
RUN ./gradlew bootJar --no-daemon

#-----------------Runtime Stage--------------
FROM eclipse-temurin:21-jre-alpine
WORKDIR /app

# Copy shaded/boot jar
COPY --from=build /workspace/build/libs/*.jar /app/app.jar
EXPOSE 8085
ENTRYPOINT ["java", "-jar", "app.jar"]