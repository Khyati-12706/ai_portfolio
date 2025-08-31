package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/generative-ai-go/genai"
	"github.com/unidoc/unioffice/document"
	"google.golang.org/api/option"
)

type FileUploadResponse struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	Filename  string `json:"filename,omitempty"`
	Content   string `json:"content,omitempty"`
	Portfolio string `json:"portfolio,omitempty"`
}

type PortfolioData struct {
	Name        string
	Title       string
	Summary     string
	Skills      []string
	Experience  []Experience
	Education   []Education
	Projects    []Project
	GeneratedAt time.Time
}

type PortfolioRequest struct {
	Profession    string `json:"profession"`
	Name          string `json:"name"`
	DOB           string `json:"dob"`
	Gender        string `json:"gender"`
	Nationality   string `json:"nationality"`
	Address       string `json:"address"`
	Email         string `json:"email"`
	Phone         string `json:"phone"`
	Education     string `json:"education"`
	Skills        string `json:"skills"`
	Projects      string `json:"projects"`
	ResumeContent string `json:"resumeContent,omitempty"`
	Theme         string `json:"theme,omitempty"`
}

type Experience struct {
	Company     string
	Position    string
	Duration    string
	Description string
}

type Education struct {
	Institution string
	Degree      string
	Duration    string
	Description string
}

type Project struct {
	Name         string
	Description  string
	Technologies []string
	Link         string
}

func main() {
	// Create upload directory if it doesn't exist
	if err := os.MkdirAll("uploads", 0755); err != nil {
		log.Fatal("Failed to create uploads directory:", err)
	}

	// Create templates directory if it doesn't exist
	if err := os.MkdirAll("templates", 0755); err != nil {
		log.Fatal("Failed to create templates directory:", err)
	}

	// Create static directory if it doesn't exist
	if err := os.MkdirAll("static", 0755); err != nil {
		log.Fatal("Failed to create static directory:", err)
	}

	// Create portfolios and resumes directories
	if err := os.MkdirAll("static/portfolios", 0755); err != nil {
		log.Fatal("Failed to create portfolios directory:", err)
	}
	if err := os.MkdirAll("static/resumes", 0755); err != nil {
		log.Fatal("Failed to create resumes directory:", err)
	}

	// Set up routes
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/upload", uploadHandler)
	http.HandleFunc("/generate", generatePortfolioHandler)
	http.HandleFunc("/portfolio/", portfolioHandler)
	http.HandleFunc("/resume/", resumeHandler)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	fmt.Println("🚀 AI Portfolio Generator starting on http://localhost:8082")
	log.Fatal(http.ListenAndServe(":8082", nil))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	tmpl := `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>AI Portfolio Generator</title>
    <link rel="stylesheet" href="/static/style.css">
</head>
<body>
    <div class="container">
        <header>
            <h1>🤖 AI Portfolio Generator</h1>
            <p>Upload your resume to automatically generate a stunning portfolio, or fill in details manually</p>
        </header>
        
        <!-- Upload Section -->
        <div class="upload-section">
            <h2>📄 Upload Resume (PDF/Word)</h2>
            <form id="uploadForm" enctype="multipart/form-data">
                <div class="file-upload">
                    <input type="file" id="resumeFile" name="resume" accept=".pdf,.docx" required>
                    <label for="resumeFile" class="file-label">
                        <span class="file-icon">📁</span>
                        <span class="file-text">Choose PDF or Word file</span>
                    </label>
                </div>
                <button type="submit" class="upload-btn">
                    <span class="btn-icon">📤</span>
                    <span class="btn-text">Upload & Generate Portfolio</span>
                </button>
            </form>
            <div id="uploadResult"></div>
        </div>

        <!-- Manual Details Form -->
        <div class="form-section">
            <h2>✍️ Or Fill Details Manually</h2>
            <form id="detailsForm">
                <div class="input-row">
                    <input type="text" name="profession" placeholder="Profession" required>
                    <input type="text" name="name" placeholder="Full Name" required>
                </div>
                <div class="input-row">
                    <input type="date" name="dob" placeholder="Date of Birth">
                    <input type="text" name="gender" placeholder="Gender">
                </div>
                <div class="input-row">
                    <input type="text" name="nationality" placeholder="Nationality">
                    <input type="email" name="email" placeholder="Email" required>
                </div>
                <input type="text" name="address" placeholder="Address">
                <input type="text" name="phone" placeholder="Phone Number">
                <textarea name="education" placeholder="Education details (comma separated)"></textarea>
                <textarea name="skills" placeholder="Skills (comma separated)"></textarea>
                <textarea name="projects" placeholder="Projects (comma separated)"></textarea>
                
                <!-- Theme Selection -->
                <div class="theme-selection">
                    <h3>🎨 Choose Theme</h3>
                    <div class="theme-options">
                        <label class="theme-option">
                            <input type="radio" name="theme" value="dark" checked>
                            <span class="theme-preview dark-theme">Dark</span>
                        </label>
                        <label class="theme-option">
                            <input type="radio" name="theme" value="minimal">
                            <span class="theme-preview minimal-theme">Minimal</span>
                        </label>
                        <label class="theme-option">
                            <input type="radio" name="theme" value="colorful">
                            <span class="theme-preview colorful-theme">Colorful</span>
                        </label>
                    </div>
                </div>
                
                <button type="submit" class="generate-btn">
                    <span class="btn-icon">🎨</span>
                    <span class="btn-text">Generate Portfolio</span>
                </button>
            </form>
        </div>

        <!-- Portfolio Result -->
        <div id="portfolioOutput"></div>
    </div>

    <script src="/static/script.js"></script>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(tmpl))
}

func uploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse multipart form
	err := r.ParseMultipartForm(10 << 20) // 10 MB max
	if err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("resume")
	if err != nil {
		http.Error(w, "Failed to get file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Validate file type
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".pdf" && ext != ".docx" {
		http.Error(w, "Only PDF and DOCX files are supported", http.StatusBadRequest)
		return
	}

	// Save uploaded file
	filename := fmt.Sprintf("%d_%s", time.Now().Unix(), header.Filename)
	filePath := filepath.Join("uploads", filename)

	dst, err := os.Create(filePath)
	if err != nil {
		http.Error(w, "Failed to save file", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	_, err = io.Copy(dst, file)
	if err != nil {
		http.Error(w, "Failed to save file", http.StatusInternalServerError)
		return
	}

	// Extract text content
	content, err := extractTextFromFile(filePath, ext)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to extract text: %v", err), http.StatusInternalServerError)
		return
	}

	// Generate enhanced resume using Gemini
	enhancedResume, err := generateEnhancedResume(context.Background(), content)
	if err != nil {
		log.Printf("Failed to enhance resume: %v", err)
		// Continue with original content if enhancement fails
		enhancedResume = content
	}

	// Save enhanced resume
	resumeID := fmt.Sprintf("resume_%d", time.Now().Unix())
	resumePath := filepath.Join("static", "resumes", resumeID+".txt")
	if err := os.WriteFile(resumePath, []byte(enhancedResume), 0644); err != nil {
		log.Printf("Failed to save enhanced resume: %v", err)
	}

	response := FileUploadResponse{
		Success:  true,
		Message:  "Resume uploaded and processed successfully",
		Filename: filename,
		Content:  content,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func extractTextFromFile(filePath, ext string) (string, error) {
	switch ext {
	case ".pdf":
		return extractTextFromPDF(filePath)
	case ".docx":
		return extractTextFromDOCX(filePath)
	default:
		return "", fmt.Errorf("unsupported file type: %s", ext)
	}
}

func extractTextFromPDF(filePath string) (string, error) {
	// Try using pdftotext command
	cmd := exec.Command("pdftotext", filePath, "-")
	output, err := cmd.Output()
	if err == nil {
		return string(output), nil
	}

	// Fallback: return a placeholder message
	return fmt.Sprintf("PDF file uploaded: %s\n[PDF text extraction requires additional setup - content will be processed based on filename and structure]", filepath.Base(filePath)), nil
}

func extractTextFromDOCX(filePath string) (string, error) {
	// Open the DOCX document
	doc, err := document.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open DOCX file: %w", err)
	}
	defer doc.Close()

	var text strings.Builder
	for _, para := range doc.Paragraphs() {
		for _, run := range para.Runs() {
			text.WriteString(run.Text())
		}
		text.WriteString("\n")
	}

	return text.String(), nil
}

func generatePortfolioHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request PortfolioRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Set up SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Send initial progress
	sendSSEMessage(w, map[string]interface{}{
		"progress": 10,
		"message":  "Initializing AI generation...",
	})

	// Get Gemini API key
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		sendSSEMessage(w, map[string]interface{}{
			"error": "GEMINI_API_KEY not set",
		})
		return
	}

	// Initialize Gemini client
	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		sendSSEMessage(w, map[string]interface{}{
			"error": fmt.Sprintf("Failed to initialize Gemini client: %v", err),
		})
		return
	}
	defer client.Close()

	sendSSEMessage(w, map[string]interface{}{
		"progress": 30,
		"message":  "Analyzing your profile...",
	})

	// Create portfolio using Gemini with streaming
	portfolioHTML, err := createPortfolioWithGeminiStreaming(ctx, client, request, w)
	if err != nil {
		sendSSEMessage(w, map[string]interface{}{
			"error": fmt.Sprintf("Failed to generate portfolio: %v", err),
		})
		return
	}

	sendSSEMessage(w, map[string]interface{}{
		"progress": 80,
		"message":  "Saving portfolio...",
	})

	// Save portfolio file
	portfolioID := fmt.Sprintf("portfolio_%d", time.Now().Unix())
	portfolioPath := filepath.Join("static", "portfolios", portfolioID+".html")
	if err := os.WriteFile(portfolioPath, []byte(portfolioHTML), 0644); err != nil {
		sendSSEMessage(w, map[string]interface{}{
			"error": "Failed to save portfolio",
		})
		return
	}

	// Final response
	finalUpdate := map[string]interface{}{
		"progress":     100,
		"message":      "Portfolio generated successfully!",
		"portfolioId":  portfolioID,
		"portfolioUrl": fmt.Sprintf("/portfolio/%s", portfolioID),
		"complete":     true,
	}

	sendSSEMessage(w, finalUpdate)
}

func sendSSEMessage(w http.ResponseWriter, data map[string]interface{}) {
	jsonData, _ := json.Marshal(data)
	fmt.Fprintf(w, "data: %s\n\n", jsonData)
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}
}

func generateEnhancedResume(ctx context.Context, originalContent string) (string, error) {
	// Get Gemini API key
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return originalContent, fmt.Errorf("GEMINI_API_KEY not set")
	}

	// Initialize Gemini client
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return originalContent, fmt.Errorf("failed to initialize Gemini client: %w", err)
	}
	defer client.Close()

	// Configure the model for resume enhancement
	model := client.GenerativeModel("gemini-1.5-flash")
	model.SetTemperature(0.7)

	// Create resume enhancement prompt
	prompt := createResumeEnhancementPrompt(originalContent)

	// Generate enhanced resume
	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return originalContent, fmt.Errorf("failed to generate enhanced resume: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return originalContent, fmt.Errorf("no enhanced resume content generated")
	}

	var enhancedResume strings.Builder
	for _, part := range resp.Candidates[0].Content.Parts {
		if txt, ok := part.(genai.Text); ok {
			enhancedResume.WriteString(string(txt))
		}
	}

	return enhancedResume.String(), nil
}

func createResumeEnhancementPrompt(resumeContent string) string {
	return fmt.Sprintf(`
You are an expert career advisor and resume writer. Based on the following resume content, create an enhanced, professional version that will make the candidate stand out to employers.

Original Resume Content:
%s

Requirements for Enhanced Resume:
1. Improve all bullet points with action verbs and quantified achievements
2. Add relevant keywords for ATS (Applicant Tracking Systems)
3. Enhance job descriptions with impact-focused language
4. Improve professional summary with compelling value proposition
5. Optimize skill descriptions and add relevant technologies
6. Ensure consistent formatting and professional tone
7. Add strategic industry keywords where appropriate
8. Enhance education section with relevant coursework or achievements
9. Improve project descriptions with technical details and outcomes
10. Maintain truthfulness while maximizing impact

Format Requirements:
- Use clear section headers (Summary, Experience, Education, Skills, Projects)
- Use consistent bullet point formatting
- Keep professional tone throughout
- Ensure ATS-friendly formatting
- Maximum 2 pages worth of content
- Use strong action verbs (Developed, Implemented, Optimized, etc.)
- Include metrics and quantifiable results where possible

Return ONLY the enhanced resume text in a clean, professional format suitable for copying to a document.
`, resumeContent)
}

func createPortfolioWithGeminiStreaming(ctx context.Context, client *genai.Client, details PortfolioRequest, w http.ResponseWriter) (string, error) {
	// Configure the model
	model := client.GenerativeModel("gemini-1.5-flash")
	model.SetTemperature(0.8)

	// Create portfolio generation prompt
	prompt := createPortfolioGenerationPrompt(details)

	// Generate portfolio with streaming
	iter := model.GenerateContentStream(ctx, genai.Text(prompt))

	var portfolioHTML strings.Builder
	chunkCount := 0

	for {
		resp, err := iter.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("streaming error: %w", err)
		}

		for _, part := range resp.Candidates[0].Content.Parts {
			if txt, ok := part.(genai.Text); ok {
				portfolioHTML.WriteString(string(txt))
				chunkCount++

				// Send progress updates every 5 chunks
				if chunkCount%5 == 0 {
					progress := 30 + (chunkCount * 50 / 100) // Scale progress from 30% to 80%
					if progress > 80 {
						progress = 80
					}
					sendSSEMessage(w, map[string]interface{}{
						"progress": progress,
						"message":  fmt.Sprintf("Generating portfolio content... (%d chunks processed)", chunkCount),
					})
				}
			}
		}
	}

	return portfolioHTML.String(), nil
}

func createPortfolioGenerationPrompt(details PortfolioRequest) string {
	theme := details.Theme
	if theme == "" {
		theme = "dark"
	}

	basePrompt := fmt.Sprintf(`
You are an expert web designer and portfolio creator. Create a stunning, modern portfolio website using the following details.

DETAILS:
Profession: %s
Name: %s
Date of Birth: %s
Gender: %s
Nationality: %s
Address: %s
Email: %s
Phone: %s
Education: %s
Skills: %s
Projects: %s
Theme: %s

DESIGN REQUIREMENTS:
- Theme: %s (see specific theme requirements below)
- Modern, professional design with smooth animations
- Responsive layout that works on all devices
- Large, readable fonts (minimum 21px for body text)
- Clean typography with proper spacing
- Include sections: Hero, About, Skills, Experience, Projects, Contact
- Add subtle hover effects and transitions
- Include print and download buttons
- Make it print-friendly
- Include meta tags for SEO
- Make it accessible

THEME SPECIFICATIONS:

%s

TECHNICAL REQUIREMENTS:
- Use modern CSS with flexbox/grid
- Include smooth scrolling navigation
- Add loading animations
- Optimize for performance
- Include print CSS
- Add download functionality
- Use font-size: 21px minimum for body text
- Include proper meta tags

Return ONLY the complete HTML document with embedded CSS and JavaScript. The design should be professional, modern, and showcase the person's skills effectively.
`, details.Profession, details.Name, details.DOB, details.Gender,
		details.Nationality, details.Address, details.Email, details.Phone,
		details.Education, details.Skills, details.Projects, theme, theme, getThemeSpecification(theme))

	// If resume content is available, include it in the prompt
	if details.ResumeContent != "" {
		basePrompt += fmt.Sprintf(`

ADDITIONAL RESUME CONTENT:
%s

Use this resume content to enhance the portfolio with more detailed information about experience, skills, and achievements.
`, details.ResumeContent)
	}

	return basePrompt
}

func getThemeSpecification(theme string) string {
	switch theme {
	case "minimal":
		return `
MINIMAL THEME:
- Color palette: White, light gray, black
- Background: Pure white (#ffffff)
- Text: Dark gray (#333333)
- Accents: Subtle gray borders
- Typography: Clean, minimal fonts
- Layout: Lots of whitespace
- Buttons: Simple, outlined style
- No gradients or shadows
- Focus on content over decoration`
	case "colorful":
		return `
COLORFUL THEME:
- Color palette: Vibrant colors (blue, green, orange, purple)
- Background: Gradient backgrounds
- Text: White or dark depending on background
- Accents: Bright, colorful elements
- Typography: Bold, modern fonts
- Layout: Dynamic, energetic design
- Buttons: Colorful gradients
- Use bright colors for highlights
- Include colorful icons and graphics`
	default: // dark
		return `
DARK THEME:
- Color palette: Dark backgrounds, light text
- Background: Dark gray to black gradients
- Text: White and light gray
- Accents: Purple and blue gradients
- Typography: Modern, clean fonts
- Layout: Elegant, sophisticated design
- Buttons: Gradient backgrounds
- Use glassmorphism effects
- Include subtle shadows and glows`
	}
}

func portfolioHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract portfolio ID from URL
	portfolioID := strings.TrimPrefix(r.URL.Path, "/portfolio/")
	if portfolioID == "" {
		http.Error(w, "Portfolio ID required", http.StatusBadRequest)
		return
	}

	// Read portfolio file
	portfolioPath := filepath.Join("static", "portfolios", portfolioID+".html")
	content, err := os.ReadFile(portfolioPath)
	if err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "Portfolio not found", http.StatusNotFound)
		} else {
			http.Error(w, "Failed to read portfolio", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "text/html")
	w.Write(content)
}

func resumeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract resume ID from URL
	resumeID := strings.TrimPrefix(r.URL.Path, "/resume/")
	if resumeID == "" {
		http.Error(w, "Resume ID required", http.StatusBadRequest)
		return
	}

	// Read enhanced resume file
	resumePath := filepath.Join("static", "resumes", resumeID+".txt")
	content, err := os.ReadFile(resumePath)
	if err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "Enhanced resume not found", http.StatusNotFound)
		} else {
			http.Error(w, "Failed to read enhanced resume", http.StatusInternalServerError)
		}
		return
	}

	// Serve as HTML with proper formatting
	html := fmt.Sprintf(`
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Enhanced Resume</title>
    <style>
        body {
            font-family: 'Arial', sans-serif;
            max-width: 800px;
            margin: 0 auto;
            padding: 2rem;
            line-height: 1.6;
            background: #f9f9f9;
            font-size: 21px;
        }
        .resume-container {
            background: white;
            padding: 3rem;
            border-radius: 10px;
            box-shadow: 0 4px 6px rgba(0,0,0,0.1);
        }
        .resume-header {
            text-align: center;
            margin-bottom: 2rem;
            padding-bottom: 1rem;
            border-bottom: 2px solid #6366f1;
        }
        .resume-content {
            white-space: pre-wrap;
            font-size: 21px;
            line-height: 1.5;
        }
        .download-btn {
            position: fixed;
            top: 20px;
            right: 20px;
            background: #6366f1;
            color: white;
            padding: 10px 20px;
            border: none;
            border-radius: 5px;
            cursor: pointer;
            text-decoration: none;
            font-weight: bold;
            font-size: 21px;
        }
        .download-btn:hover {
            background: #4f46e5;
        }
        @media print {
            body { background: white; }
            .download-btn { display: none; }
            .resume-container { box-shadow: none; }
        }
    </style>
</head>
<body>
    <a href="#" onclick="window.print()" class="download-btn">📄 Print Resume</a>
    <div class="resume-container">
        <div class="resume-header">
            <h1>Enhanced Resume</h1>
            <p>AI-optimized for better job opportunities</p>
        </div>
        <div class="resume-content">%s</div>
    </div>
</body>
</html>`, string(content))

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}
