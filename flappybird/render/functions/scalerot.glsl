void ScaleRot(in float scale, in float rotation, in vec2 inPos, out vec2 outPos, out vec2 xAx, out vec2 yAx) {
    float c = cos(rotation)*scale;
    float s = sin(rotation)*scale;
    xAx = vec2(c, s);
    yAx = vec2(-s, c);
    outPos = inPos * scale;
}