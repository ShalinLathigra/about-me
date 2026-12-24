workspace "About Me" "Website combining several services into one convenient place" {

    !identifiers hierarchical

    model {
        user = person "User"
        authenticator = softwareSystem "Auth Service" "Handles login + provides security token"
        contentTracker = softwareSystem "Content Tracking System" "Media I've consumed, media I'd like to consume"
        mealPlanner = softwareSystem "Meal Planner System" "Shared meal planning, recipe repo, and grocery planner"
        microBoard = softwareSystem "Microscope TTRPG" "Fun thing to do with LeBlanc!"
        wordADay = softwareSystem "Daily Writing Quests" "NYT style, but writing prompts."

        user -> authenticator "Creates Session"
        user -> contentTracker "Uses"
        user -> mealPlanner "Uses"
        user -> microBoard "Uses"
        user -> wordADay "Uses"
        contentTracker -> authenticator "Check Against"
        mealPlanner -> authenticator "Check Against"
        microBoard -> authenticator "Check Against"
        wordADay -> authenticator "Check Against"
    }

    views {
        systemLandscape "AboutMe" {
            include *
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
        scope landscape
    }
}