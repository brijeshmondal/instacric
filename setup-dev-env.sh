#!/bin/bash

# Development Tools Environment Setup Script
# This script sets up Java, Maven, and Flutter in the user's environment

# Development tools directory
DEV_TOOLS_DIR="$HOME/dev-tools"

# Java Setup
export JAVA_HOME="$DEV_TOOLS_DIR/jdk-17.0.2.jdk/Contents/Home"
export PATH="$JAVA_HOME/bin:$PATH"

# Maven Setup
export MAVEN_HOME="$DEV_TOOLS_DIR/apache-maven-3.9.4"
export PATH="$MAVEN_HOME/bin:$PATH"

# Flutter Setup
export FLUTTER_HOME="$DEV_TOOLS_DIR/flutter"
export PATH="$FLUTTER_HOME/bin:$PATH"

# Verify installations
echo "🔧 Development Tools Environment Setup"
echo "======================================="

if [ -x "$JAVA_HOME/bin/java" ]; then
    echo "✅ Java JDK 17 - Available at: $JAVA_HOME"
    java -version
else
    echo "❌ Java JDK 17 - Not found"
fi

echo ""

if [ -x "$MAVEN_HOME/bin/mvn" ]; then
    echo "✅ Apache Maven - Available at: $MAVEN_HOME"
    mvn -version | head -1
else
    echo "❌ Apache Maven - Not found"
fi

echo ""

if [ -x "$FLUTTER_HOME/bin/flutter" ]; then
    echo "✅ Flutter SDK - Available at: $FLUTTER_HOME"
    echo "   Note: Xcode command line tools may be required for iOS development"
else
    echo "❌ Flutter SDK - Not found"
fi

echo ""
echo "🎯 Usage Instructions:"
echo "   To use these tools in your terminal, run:"
echo "   source ~/dev-tools/setup-env.sh"
echo ""
echo "   Or add this line to your ~/.zshrc file for permanent setup:"
echo "   source ~/dev-tools/setup-env.sh"
echo ""
echo "📝 Tools installed in: $DEV_TOOLS_DIR"
echo "   - Can be used by any project on this system"
echo "   - No admin privileges required"
echo "   - Completely portable"
