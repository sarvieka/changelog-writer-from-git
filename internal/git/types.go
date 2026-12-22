package git

// Commit represents one Git commit.

// creating a commit object: defining a blueprint (class) => "struct"
type Commit struct{
	Hash   string
	Subject string
}
/*
in java: 
public class Commit {

	public String hash; 
	public String subject;
	
	}

Capitalization (Name vs name): In Go, starting Name with an uppercase N automatically makes it public. If you wrote name string (lowercase), it would be private to that package.
*/
