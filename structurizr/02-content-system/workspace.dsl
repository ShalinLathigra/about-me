workspace "Content Tracker" "My Past/Present/Future Content Tracking" {

    !identifiers hierarchical

    model {
        archetypes {
            application = container
            database = container {
                tags "Database"
            }
        }
        user = person "User"
        admin = person "Admin (me)"
        contentTracker = softwareSystem "Content Tracking System" {
            staticContent = container "Static Content" {
                technology "Directory"
                description "HTML, CSS, JS code"
            }
            frontend = application "HTML Web Page + JS Code" {
                technology "HTML/JS"
            }
            backend = application "Backend Go Code" {
                technology "Go"

                markdownParser = component "Markdown Parser" {
                    description ""
                    technology "Go"
                }
                reviewService = component "Review service" {
                    description ""
                    technology "Go"
                }
                commentService = component "Comment Service" {
                    description ""
                    technology "Go"
                }
            }
            db = database "Database Schema"
            templateStore = container "Template Store" {
                description "Collection of HTML Templates"
                technology "Directory"
            }
            reviewStore = container "Review Store" {
                description "Collection of HTML Templates"
                technology "Directory"
            }
        }
        authenticator = softwareSystem "Authenticator Service"
        user -> contentTracker.staticContent "loads"
        user -> contentTracker.frontend "CRUDs entries"
        contentTracker.staticContent -> contentTracker.frontend "serves"
        contentTracker.frontend -> contentTracker.backend "Sends Requests" "HTTP"
        contentTracker.backend -> authenticator "Check Session"
        contentTracker.backend -> contentTracker.db "Reads from and writes to"
        contentTracker.backend -> contentTracker.frontend "Forwards Responses" "HTTP"

        admin -> contentTracker.templateStore "Create Edit templates directly"
        user -> contentTracker.backend.reviewService "Create Read Update Delete" "HTTP /review"
        contentTracker.backend.reviewService -> contentTracker.reviewStore "Save Markdown" "File"

    }

    views {
        systemContext contentTracker "Diagram1" {
            include *
        }

        container contentTracker "Diagram2" {
            include *
        }

        component contentTracker.backend "Diagram3" {
            include *
            autoLayout lr
        }


        styles {
            element "Element" {
                color #55aa55
                stroke #55aa55
                strokeWidth 7
                shape roundedbox
            }
            element "Person" {
                shape person
            }
            element "Database" {
                shape cylinder
            }
            element "Boundary" {
                strokeWidth 5
            }
            relationship "Relationship" {
                thickness 4
            }
        }
    }

    configuration {
        scope softwareSystem
    }
}