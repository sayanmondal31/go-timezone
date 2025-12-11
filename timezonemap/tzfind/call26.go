package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call26(lat, lng float64) int {
	if lat < 45.421424 {
		if lat < 37.761205 {
			if lng < 28.374229 {
				if lng < 15.587107 {
					if lng < 11.880113 {
						if lat < 32.597374 {
							if tzpolygon.Poly[1702].Contains(lat, lng) {
								return 4
							}
							if tzpolygon.Poly[1703].Contains(lat, lng) {
								return 51
							} else {
								return 50
							}
						} else if lng < 8.410239 {
							if lat < 34.946790 {
								if tzpolygon.Poly[1704].Contains(lat, lng) {
									return 51
								} else {
									return 4
								}
							} else {
								if tzpolygon.Poly[1705].Contains(lat, lng) {
									return 51
								}
								if tzpolygon.Poly[1706].Contains(lat, lng) {
									return 51
								} else {
									return 4
								}
							}
						} else {
							if tzpolygon.Poly[1707].Contains(lat, lng) {
								return 4
							}
							if tzpolygon.Poly[1708].Contains(lat, lng) {
								return 4
							}
							if tzpolygon.Poly[1709].Contains(lat, lng) {
								return 50
							}
							if tzpolygon.Poly[1710].Contains(lat, lng) {
								return 356
							} else {
								return 51
							}
						}
					} else if lat < 36.285271 {
						if lat < 33.282408 {
							return 50
						} else if lng < 13.530323 {
							return 346
						} else {
							return 356
						}
					} else {
						return 356
					}
				} else if lat < 33.140906 {
					if tzpolygon.Poly[1711].Contains(lat, lng) {
						return 13
					} else {
						return 50
					}
				} else if lng < 16.206959 {
					return 356
				} else if lng < 24.256735 {
					return 321
				} else {
					if tzpolygon.Poly[1712].Contains(lat, lng) {
						return 336
					} else {
						return 321
					}
				}
			} else if lat < 34.105119 {
				if lng < 34.567324 {
					if lat < 28.327764 {
						if tzpolygon.Poly[1713].Contains(lat, lng) {
							return 272
						} else {
							return 13
						}
					} else {
						if tzpolygon.Poly[1714].Contains(lat, lng) {
							return 237
						}
						if tzpolygon.Poly[1715].Contains(lat, lng) {
							return 245
						} else {
							return 13
						}
					}
				} else if lat < 30.769331 {
					if lng < 37.397452 {
						if tzpolygon.Poly[1716].Contains(lat, lng) {
							return 13
						}
						if tzpolygon.Poly[1717].Contains(lat, lng) {
							return 245
						}
						if tzpolygon.Poly[1718].Contains(lat, lng) {
							return 272
						} else {
							return 214
						}
					} else {
						if tzpolygon.Poly[1719].Contains(lat, lng) {
							return 214
						} else {
							return 272
						}
					}
				} else if lng < 37.397452 {
					if lat < 32.437225 {
						if lng < 35.982388 {
							if tzpolygon.Poly[1720].Contains(lat, lng) {
								return 214
							}
							if tzpolygon.Poly[1721].Contains(lat, lng) {
								return 245
							} else {
								return 238
							}
						} else {
							if tzpolygon.Poly[1722].Contains(lat, lng) {
								return 231
							}
							if tzpolygon.Poly[1723].Contains(lat, lng) {
								return 231
							}
							if tzpolygon.Poly[1724].Contains(lat, lng) {
								return 272
							} else {
								return 214
							}
						}
					} else if lng < 36.015275 {
						if lat < 33.271172 {
							if tzpolygon.Poly[1725].Contains(lat, lng) {
								return 214
							}
							if tzpolygon.Poly[1726].Contains(lat, lng) {
								return 225
							}
							if tzpolygon.Poly[1727].Contains(lat, lng) {
								return 225
							}
							if tzpolygon.Poly[1728].Contains(lat, lng) {
								return 231
							}
							if tzpolygon.Poly[1729].Contains(lat, lng) {
								return 238
							} else {
								return 245
							}
						} else {
							if tzpolygon.Poly[1730].Contains(lat, lng) {
								return 231
							}
							if tzpolygon.Poly[1731].Contains(lat, lng) {
								return 231
							}
							if tzpolygon.Poly[1732].Contains(lat, lng) {
								return 245
							}
							if tzpolygon.Poly[1733].Contains(lat, lng) {
								return 245
							} else {
								return 225
							}
						}
					} else {
						if tzpolygon.Poly[1734].Contains(lat, lng) {
							return 214
						}
						if tzpolygon.Poly[1735].Contains(lat, lng) {
							return 214
						}
						if tzpolygon.Poly[1736].Contains(lat, lng) {
							return 214
						}
						if tzpolygon.Poly[1737].Contains(lat, lng) {
							return 225
						}
						if tzpolygon.Poly[1738].Contains(lat, lng) {
							return 225
						} else {
							return 231
						}
					}
				} else {
					if tzpolygon.Poly[1739].Contains(lat, lng) {
						return 220
					}
					if tzpolygon.Poly[1740].Contains(lat, lng) {
						return 231
					}
					if tzpolygon.Poly[1741].Contains(lat, lng) {
						return 272
					} else {
						return 214
					}
				}
			} else if lng < 34.855318 {
				if lng < 29.729699 {
					if tzpolygon.Poly[1742].Contains(lat, lng) {
						return 321
					} else {
						return 336
					}
				} else if lat < 35.384917 {
					if tzpolygon.Poly[1743].Contains(lat, lng) {
						return 236
					} else {
						return 261
					}
				} else {
					if tzpolygon.Poly[1744].Contains(lat, lng) {
						return 236
					} else {
						return 336
					}
				}
			} else if lat < 34.692354 {
				if tzpolygon.Poly[1745].Contains(lat, lng) {
					return 231
				} else {
					return 225
				}
			} else if lng < 37.541449 {
				if lat < 36.226779 {
					if tzpolygon.Poly[1746].Contains(lat, lng) {
						return 336
					}
					if tzpolygon.Poly[1747].Contains(lat, lng) {
						return 336
					} else {
						return 231
					}
				} else {
					if tzpolygon.Poly[1748].Contains(lat, lng) {
						return 231
					}
					if tzpolygon.Poly[1749].Contains(lat, lng) {
						return 231
					} else {
						return 336
					}
				}
			} else {
				if tzpolygon.Poly[1750].Contains(lat, lng) {
					return 336
				} else {
					return 231
				}
			}
		} else {
			return call21(lat, lng)
		}
	} else if lat < 53.725332 {
		if lng < 10.492294 {
			if lat < 47.808465 {
				if lng < 8.979315 {
					if lat < 46.463702 {
						if lng < 6.959839 {
							if tzpolygon.Poly[1751].Contains(lat, lng) {
								return 356
							}
							if tzpolygon.Poly[1752].Contains(lat, lng) {
								return 377
							} else {
								return 352
							}
						} else if lng < 7.969577 {
							if tzpolygon.Poly[1753].Contains(lat, lng) {
								return 352
							}
							if tzpolygon.Poly[1754].Contains(lat, lng) {
								return 352
							}
							if tzpolygon.Poly[1755].Contains(lat, lng) {
								return 377
							} else {
								return 356
							}
						} else {
							if tzpolygon.Poly[1756].Contains(lat, lng) {
								return 377
							}
							if tzpolygon.Poly[1757].Contains(lat, lng) {
								return 377
							} else {
								return 356
							}
						}
					} else if lng < 6.959839 {
						if tzpolygon.Poly[1758].Contains(lat, lng) {
							return 377
						}
						if tzpolygon.Poly[1759].Contains(lat, lng) {
							return 377
						} else {
							return 352
						}
					} else if lng < 7.969577 {
						if tzpolygon.Poly[1760].Contains(lat, lng) {
							return 323
						}
						if tzpolygon.Poly[1761].Contains(lat, lng) {
							return 352
						}
						if tzpolygon.Poly[1762].Contains(lat, lng) {
							return 352
						} else {
							return 377
						}
					} else {
						if tzpolygon.Poly[1763].Contains(lat, lng) {
							return 328
						}
						if tzpolygon.Poly[1764].Contains(lat, lng) {
							return 377
						} else {
							return 323
						}
					}
				} else if lat < 46.859075 {
					if lng < 9.735805 {
						if tzpolygon.Poly[1765].Contains(lat, lng) {
							return 356
						} else {
							return 377
						}
					} else {
						if tzpolygon.Poly[1766].Contains(lat, lng) {
							return 356
						}
						if tzpolygon.Poly[1767].Contains(lat, lng) {
							return 356
						}
						if tzpolygon.Poly[1768].Contains(lat, lng) {
							return 371
						}
						if tzpolygon.Poly[1769].Contains(lat, lng) {
							return 371
						} else {
							return 377
						}
					}
				} else if lng < 10.079184 {
					if lng < 9.529250 {
						if tzpolygon.Poly[1770].Contains(lat, lng) {
							return 323
						}
						if tzpolygon.Poly[1771].Contains(lat, lng) {
							return 369
						} else {
							return 377
						}
					} else {
						if tzpolygon.Poly[1772].Contains(lat, lng) {
							return 323
						}
						if tzpolygon.Poly[1773].Contains(lat, lng) {
							return 323
						}
						if tzpolygon.Poly[1774].Contains(lat, lng) {
							return 369
						}
						if tzpolygon.Poly[1775].Contains(lat, lng) {
							return 377
						}
						if tzpolygon.Poly[1776].Contains(lat, lng) {
							return 377
						} else {
							return 371
						}
					}
				} else if lat < 46.997125 {
					if lng < 10.376011 {
						if tzpolygon.Poly[1777].Contains(lat, lng) {
							return 377
						} else {
							return 371
						}
					} else {
						if tzpolygon.Poly[1778].Contains(lat, lng) {
							return 377
						} else {
							return 371
						}
					}
				} else {
					if tzpolygon.Poly[1779].Contains(lat, lng) {
						return 323
					} else {
						return 371
					}
				}
			} else if lat < 50.590613 {
				if lng < 7.716329 {
					if lat < 49.199539 {
						if tzpolygon.Poly[1780].Contains(lat, lng) {
							return 352
						} else {
							return 323
						}
					} else if lng < 6.328347 {
						if lat < 49.895076 {
							if lng < 5.634355 {
								if tzpolygon.Poly[1781].Contains(lat, lng) {
									return 352
								} else {
									return 325
								}
							} else {
								if tzpolygon.Poly[1782].Contains(lat, lng) {
									return 323
								}
								if tzpolygon.Poly[1783].Contains(lat, lng) {
									return 325
								}
								if tzpolygon.Poly[1784].Contains(lat, lng) {
									return 352
								} else {
									return 344
								}
							}
						} else {
							if tzpolygon.Poly[1785].Contains(lat, lng) {
								return 323
							}
							if tzpolygon.Poly[1786].Contains(lat, lng) {
								return 323
							}
							if tzpolygon.Poly[1787].Contains(lat, lng) {
								return 323
							}
							if tzpolygon.Poly[1788].Contains(lat, lng) {
								return 344
							} else {
								return 325
							}
						}
					} else {
						if tzpolygon.Poly[1789].Contains(lat, lng) {
							return 325
						}
						if tzpolygon.Poly[1790].Contains(lat, lng) {
							return 344
						}
						if tzpolygon.Poly[1791].Contains(lat, lng) {
							return 352
						}
						if tzpolygon.Poly[1792].Contains(lat, lng) {
							return 352
						} else {
							return 323
						}
					}
				} else {
					if tzpolygon.Poly[1793].Contains(lat, lng) {
						return 352
					} else {
						return 323
					}
				}
			} else if lng < 7.716329 {
				if lat < 52.157972 {
					if lng < 6.328347 {
						if lat < 51.374293 {
							if lng < 5.634355 {
								if tzpolygon.Poly[1794].Contains(lat, lng) {
									return 318
								} else {
									return 325
								}
							} else if lat < 50.982453 {
								if tzpolygon.Poly[1795].Contains(lat, lng) {
									return 318
								}
								if tzpolygon.Poly[1796].Contains(lat, lng) {
									return 325
								} else {
									return 323
								}
							} else {
								if tzpolygon.Poly[1797].Contains(lat, lng) {
									return 323
								}
								if tzpolygon.Poly[1798].Contains(lat, lng) {
									return 325
								} else {
									return 318
								}
							}
						} else {
							if tzpolygon.Poly[1799].Contains(lat, lng) {
								return 323
							}
							if tzpolygon.Poly[1800].Contains(lat, lng) {
								return 325
							} else {
								return 318
							}
						}
					} else {
						if tzpolygon.Poly[1801].Contains(lat, lng) {
							return 318
						} else {
							return 323
						}
					}
				} else {
					if tzpolygon.Poly[1802].Contains(lat, lng) {
						return 318
					} else {
						return 323
					}
				}
			} else {
				return 323
			}
		} else if lng < 24.626441 {
			return call22(lat, lng)
		} else {
			return call23(lat, lng)
		}
	} else {
		return call24(lat, lng)
	}
}
