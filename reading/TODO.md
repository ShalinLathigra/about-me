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
