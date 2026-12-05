#ifndef UTILS_H
#define UTILS_H

namespace utils
{

// Row-major 2x2 matrix.
struct Mat2
{
    double m_values[2][2];
};

inline Mat2 makeMat2(double a00, double a01, double a10, double a11)
{
    Mat2 out;
    out.m_values[0][0] = a00;
    out.m_values[0][1] = a01;
    out.m_values[1][0] = a10;
    out.m_values[1][1] = a11;
    return out;
}

// out = a * b
inline Mat2 mat2Multiply(const Mat2& a, const Mat2& b)
{
    const double a00 = a.m_values[0][0];
    const double a01 = a.m_values[0][1];
    const double a10 = a.m_values[1][0];
    const double a11 = a.m_values[1][1];

    const double b00 = b.m_values[0][0];
    const double b01 = b.m_values[0][1];
    const double b10 = b.m_values[1][0];
    const double b11 = b.m_values[1][1];

    Mat2 out;
    out.m_values[0][0] = a00 * b00 + a01 * b10;
    out.m_values[0][1] = a00 * b01 + a01 * b11;
    out.m_values[1][0] = a10 * b00 + a11 * b10;
    out.m_values[1][1] = a10 * b01 + a11 * b11;
    return out;
}

} // namespace utils

#endif // UTILS_H
