# Reading


Alrighty, so the end goal here is a scrolling webpage that lets me scroll or search
through the reviews I write

In the first version, reviews will be straight HTML files that exist on the server
These files will take a lot of writing

This will be divided into 3 types of pages:

Reading Landing Page
- These are all of the books I have read!
- Click here for my reviews on Reading History (Hindsight)
	- Link to the most recent entry
		- This should use the Pending List
	- Click here for a random title to review
		- Click to regenerate
		- Click other button to jump straight to mid-edit review for this book
			- should auto-populate some things
			- Alternatively, additional button to "close" the book and stub it w/ notes
- Click here for my TBR (Foresight)
- Show the books I'm currently reading (Sight-sight)
	- Should have a popup form or something for me to submit a review and mark it "finished"
- Start Book button
	- Author, Title, Series, number in series, any extra notes

Review list
- HTMX which requests the list of reviews from the go server
	- For each review found, will provide:
		- Book Title
		- Review title
		- Vibe Check
		- Rating / 5
		- Date Posted
		- Thumbnail/photo
		- Reader Account Name (By default, shalinl)
	- Will be paged, the returned HTML will be a template made using Go
		(make once, cache until a change happens

Review Template
- HTML Template
	- Book Title (plain text)
	- Review Title (plain text)
	- Vibe Check (plain text)
	- Rating/5 (String)
	- Date Posted (Date)
	- Photo of the book somehow
	- Review Content
	- "Load More Comments" button (Stub for now)
- Populated using Go text templating engine
	- Text file with the page HTML stub, populates the contents on request
		- Caches the file for return later
		- Template doesn't auto-populate the comments!
- Info retrieved from Database
	- Photo path stored in database too
	- Same with the HTML path

New Review Form
- Basically just a form
	- Should have a backend route that lets me ask for the review form for a specific
		book!
- Pick a book to review (or it's auto-filled)
- Fill in:
	- Book Title (plain text)
	- Review Title (plain text)
	- Vibe Check (plain text)
	- Rating/5 (String)
	- Date Posted (Date)
	- Photo of the book somehow
	- Review Content
- Submit button
- Clear button
	- Clear clears all content, don't worry too much about it


# Review HTTP Requests handling


- /reading/ will return the static HTML
	- /reading/reviews/ links to a specific review's HTML Code
		- Reviews are actually little snippets of html, not a complete page
		- This means that for them to be actually used, they need to be requested through the API
- /api/reading/ will capture any NON handled message, return an error message saying "This is Unsupported" to make it really easy to capture.
	- /api/reading/v1/reviews?title=book-name 
		- `title` is a string identifying the specific book title
			- This takes the review template and applies data from DB + the static HTM
	- /api/reading/v1/reviews/?page=###
		- Trailing / means we're retrieving one or more values
		- / with no specified page is equivalent to /reviews/?page=0
		- Retrieved several records formatted for scrolling through
	- /api/reading/v1/reviews/latest
		- Fetches the most recently added review page
	- /api/reading/v1/thumbnails/?page=###


So, basically, from the main reading page, we're going to call out for the first
	page of thumbnails. These get loaded in to an HTML patch that is able to hold them
		- If there are more records that can be loaded
			(i.e. if we asked for page 1 and all entries fit on page 1)
			then no additional loading is possible
			- Otherwise we'll attach a bit at the bottom that you can click to load
				more entries
			- Both of these requests go through /api/reading/v1/thumbnails/?page=###

Now then, from here, two other options exist. You can click a specific thumbnail to
	load up that particular review in the reviews template
	- This will link to the /api/reading/v1/reviews?title=book-name route which
		does what I said earlier

Other option is to click the "view all" button for reviews which brings you to a
	single screen which just scrolls through all of the reviews that I've posted
	- This will use the /reviews/?page=### route

First thing to implement is the thumbnail because it should be pretty contained and I
	already have the HTML for the reading page started.
