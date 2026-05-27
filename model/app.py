"""
Simple AI Model Service — keyword-based text classification.

This is intentionally simple to focus on architecture, not accuracy.
In production, replace with a real ML model.
"""

from flask import Flask, request, jsonify

app = Flask(__name__)


def classify(text: str) -> dict:
    """
    Simple keyword-based classifier.
    Returns label and confidence score.
    """
    text_lower = text.lower()

    positive_keywords = ["love", "great", "amazing", "good", "excellent", "happy", "wonderful", "fantastic"]
    negative_keywords = ["hate", "bad", "terrible", "awful", "horrible", "angry", "worst", "disgusting"]

    pos_count = sum(1 for word in positive_keywords if word in text_lower)
    neg_count = sum(1 for word in negative_keywords if word in text_lower)

    if pos_count > neg_count:
        confidence = min(0.5 + (pos_count * 0.15), 0.95)
        return {"label": "positive", "confidence": round(confidence, 2)}
    elif neg_count > pos_count:
        confidence = min(0.5 + (neg_count * 0.15), 0.95)
        return {"label": "negative", "confidence": round(confidence, 2)}
    else:
        return {"label": "neutral", "confidence": 0.5}


@app.route("/predict", methods=["POST"])
def predict():
    data = request.get_json()

    if not data or "input" not in data:
        return jsonify({"error": "input is required"}), 400

    text = data["input"].strip()
    if not text:
        return jsonify({"error": "input cannot be empty"}), 400

    result = classify(text)
    return jsonify(result), 200


@app.route("/health", methods=["GET"])
def health():
    return jsonify({"status": "ok"}), 200


if __name__ == "__main__":
    print("model service starting on :5000")
    app.run(host="0.0.0.0", port=5000)
