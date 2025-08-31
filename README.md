# 🤖 AI Portfolio Generator

A powerful web application that generates stunning professional portfolios using AI. Upload your resume (PDF/Word) or fill in details manually, and let AI create a beautiful, modern portfolio website for you.

## ✨ Features

- **📄 Resume Upload & Parsing**: Upload PDF or Word documents and automatically extract content
- **🤖 AI-Powered Generation**: Uses Google Gemini AI to create professional portfolios
- **🎨 Dark Theme Design**: Modern, elegant dark interface with smooth animations
- **📱 Responsive Layout**: Works perfectly on desktop, tablet, and mobile devices
- **⚡ Real-time Processing**: Instant feedback and progress updates
- **💾 Enhanced Resume**: AI improves and optimizes your resume content
- **🎯 ATS-Friendly**: Generated portfolios are optimized for Applicant Tracking Systems

## 🚀 Quick Start

### Prerequisites

- Go 1.19 or higher
- Google Gemini API key

### Installation

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd ai_portfolio
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Set up your Gemini API key**
   ```bash
   # Copy the example environment file
   cp env.example .env
   
   # Edit .env and add your Gemini API key
   # Get your API key from: https://makersuite.google.com/app/apikey
   ```

4. **Run the application**
   ```bash
   go run main.go
   ```

5. **Open your browser**
   ```
   http://localhost:8082
   ```

## 🔧 Configuration

### Environment Variables

Create a `.env` file in the root directory:

```env
# Required: Google Gemini API Key
GEMINI_API_KEY=your_gemini_api_key_here

# Optional: Server Configuration
PORT=8082
HOST=localhost
```

### Getting a Gemini API Key

1. Visit [Google AI Studio](https://makersuite.google.com/app/apikey)
2. Sign in with your Google account
3. Click "Create API Key"
4. Copy the generated key to your `.env` file

## 📖 Usage

### Method 1: Upload Resume

1. **Upload your resume** (PDF or Word format)
2. **Review extracted content** - AI will parse and enhance your resume
3. **Generate portfolio** - Click "Generate Portfolio" to create your website
4. **View & Download** - Your portfolio is ready to share!

### Method 2: Manual Entry

1. **Fill in your details** in the form
2. **Add your skills, education, and projects**
3. **Generate portfolio** - AI creates a professional website
4. **Customize further** - Download and modify as needed

## 🛠️ Technical Details

### Architecture

- **Backend**: Go with standard HTTP server
- **Frontend**: Vanilla JavaScript with modern CSS
- **AI**: Google Gemini 1.5 Flash model
- **File Processing**: PDF and DOCX parsing
- **Styling**: Dark theme with glassmorphism effects

### File Structure

```
ai_portfolio/
├── main.go              # Main application server
├── go.mod               # Go dependencies
├── go.sum               # Dependency checksums
├── env.example          # Environment variables template
├── README.md            # This file
├── static/              # Static assets
│   ├── style.css        # Dark theme styles
│   ├── script.js        # Frontend JavaScript
│   ├── portfolios/      # Generated portfolios
│   └── resumes/         # Enhanced resumes
├── uploads/             # Uploaded files
└── templates/           # Template files
```

### Dependencies

- `github.com/google/generative-ai-go/genai` - Google Gemini AI
- `github.com/unidoc/unioffice/document` - Word document parsing
- `google.golang.org/api/option` - Google API options

## 🎨 Design Features

- **Dark Theme**: Elegant dark backgrounds with light text
- **Glassmorphism**: Translucent panels with backdrop blur
- **Gradient Accents**: Purple gradients for buttons and highlights
- **Smooth Animations**: Hover effects and transitions
- **Responsive Grid**: Adapts to any screen size
- **Modern Typography**: Clean, readable fonts

## 🔒 Security

- File upload validation
- API key environment variable protection
- Input sanitization
- Secure file handling

## 🚀 Deployment

### Local Development
```bash
go run main.go
```

### Production Build
```bash
go build -o ai_portfolio main.go
./ai_portfolio
```

### Docker (Optional)
```dockerfile
FROM golang:1.21-alpine
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o ai_portfolio main.go
EXPOSE 8082
CMD ["./ai_portfolio"]
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

## 📝 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🙏 Acknowledgments

- Google Gemini AI for powerful text generation
- Unidoc for Word document parsing
- The Go community for excellent tooling

## 🆘 Support

If you encounter any issues:

1. Check that your Gemini API key is correctly set
2. Ensure all dependencies are installed
3. Verify file permissions for uploads directory
4. Check the console for error messages

For PDF parsing issues, you may need to install `pdftotext`:
- **Windows**: Install Poppler and add to PATH
- **macOS**: `brew install poppler`
- **Linux**: `sudo apt-get install poppler-utils`

---

**Made with ❤️ and AI**











