### MY PROMPT : 

I have a company CSV dataset. I want to build a company search application around it.

Build everything using Go for the backend and React for the frontend unless I explicitly mention another stack. I want a ready-to-run ZIP folder, an efficient project structure and straightforward explanations.

I've provided the company CSV. Analyse its structure and build the search functionality around the actual data.

I want to keep this exact search logic. Don't replace it with Elasticsearch, MongoDB text search, external search libraries or any other search approach.

The search should work entirely through the Go backend using the logic we've discussed:

1. Classify the input as a company name or company number.
2. Normalise company names by removing punctuation, converting to lowercase and ignoring common suffixes.
3. Use Damerau-Levenshtein distance for typo-tolerant matching.
4. Support partial word matches, split/joined words and different word orders.
5. Calculate the matching score using 88% word-match quality and 12% company-name coverage.
6. Apply the 0.94 multiplier to historical-name matches so current names get priority.
7. Rank results by score and apply state and status filters.
8. Handle company-number searches separately, supporting exact, partial and typo-tolerant matches.

Keep the implementation modular in Go, with text normalisation, name matching, scoring and number matching separated.

The CSV I provided is the source dataset. Preserve its data and existing search behaviour.

I want improvements to the implementation, performance and code quality, but **do not change the underlying search methodology or scoring logic** without discussing it with me first.

### AI :
I'll keep the Go backend organised around independent responsibilities.

The search implementation will handle:
- Text normalisation.
- Fuzzy string matching.
- Company-name scoring.
- Historical-name matching.
- Company-number matching.
- Result ranking and filtering.

MY PROMPT: Make sure the search handles misspellings, abbreviations, previous company names and words in different orders.

AI : The search engine uses multiple matching techniques.
1. Normalises company names by removing punctuation and common suffixes.
2. Uses Damerau-Levenshtein distance for typo detection.
3. Supports partial word matching.
4. Handles split and joined words.
5. Scores matches and ranks companies.
6. Applies a lower weight to historical-name matches.
During testing, an issue was identified where a historical company name could outrank a current company name. This was addressed using oldNameWeight.

MY PROMPT :

Redesign this UI to feel warm, distinctive, premium and genuinely delightful to use.

I want a warm editorial aesthetic rather than a bland, generic SaaS dashboard.

Use ivory, cream, muted terracotta, warm browns, subtle olive and charcoal. Add expressive serif typography, subtle shadows, delicate borders and thoughtful spacing.

Introduce tasteful micro-interactions, smooth hover states, gentle transitions, subtle entrance animations and satisfying focus states.

Don't overdo animations, gradients, glassmorphism or rounded cards.

Preserve all existing functionality, data and search behaviour. Focus on transforming the visual experience, not rebuilding the application's logic.

AI :

I'll approach the design like a printed company register.

The search area will have a layered paper appearance, company entries will have subtle depth, and status indicators will resemble understated ink stamps.

I'll also add reduced-motion support and ensure the layout works on mobile and desktop.