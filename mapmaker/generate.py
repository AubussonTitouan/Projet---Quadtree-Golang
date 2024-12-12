from PIL import Image
import numpy as np

# Définition des blocs et leurs couleurs associées
BLOCKS = {
    0: (255, 0, 0),     # Rouge (ajouté à partir de votre image)
    1: (0, 255, 0),     # Vert (ajouté à partir de votre image)
    2: (0, 0, 255),     # Bleu (ajouté à partir de votre image)
    3: (255, 255, 0),   # Jaune (ajouté à partir de votre image)
    4: (0, 255, 255),   # Cyan (ajouté à partir de votre image)
    5: (255, 0, 255),  # Magenta (ajouté à partir de votre image)
    6: (255, 165, 0),  # Orange (ajouté à partir de votre image)
    7: (0, 0, 0),     # Noir (ajouté à partir de votre image)
    8: (255, 255, 255) # Blanc (ajouté à partir de votre image)
}

def color_distance(c1,c2):
    '''d = {} distance between two colors(3)'''
    rgb1, rgb2 = np.array(c1)/255, np.array(c2)/255
    rm = 0.5*(rgb1[0]+rgb2[0])
    d = sum((2+rm,4,3-rm)*(rgb1-rgb2)**2)**0.5
    return d

def closest_block(color):
    """Trouve le bloc ayant la couleur la plus proche"""
    return min(BLOCKS, key=lambda block: color_distance(color, BLOCKS[block]))

def image_to_map(image_path, map_width, map_height):
    """
    Convertit une image en carte textuelle avec des blocs
    :param image_path: Chemin de l'image
    :param map_width: Largeur de la carte en blocs
    :param map_height: Hauteur de la carte en blocs
    :return: Carte textuelle (liste de chaînes)
    """
    # Charger l'image et redimensionner
    img = Image.open(image_path).convert("RGB")
    img = img.resize((map_width, map_height))



    # Conversion de chaque pixel en bloc
    map_data = []
    for y in range(map_height):
        row = []
        for x in range(map_width):
            pixel_color = img.getpixel((x, y))
            block = closest_block(pixel_color)
            row.append(str(block))
        map_data.append("".join(row))
    
    return map_data

def save_map(map_data, output_path):
    """Sauvegarde la carte textuelle dans un fichier"""
    with open(output_path, "w") as f:
        f.write("\n".join(map_data))

# Exemple d'utilisation
if __name__ == "__main__":
    # Chemin de l'image source
    image_path = "/var/home/E248353Z/reseau/Perso/Documents/dev/Go/r1.01.sae.groupe2.eq01.aubusson-titouan_guchet-pierre/mapmaker/pokemon.webp"  # Remplace par le chemin de ton image
    # Dimensions de la carte
    map_width = 500
    map_height = 500

    # Convertir l'image en carte
    map_data = image_to_map(image_path, map_width, map_height)

    # Sauvegarder la carte dans un fichier texte
    output_path = "/var/home/E248353Z/reseau/Perso/Documents/dev/Go/r1.01.sae.groupe2.eq01.aubusson-titouan_guchet-pierre/floor-files/yo"
    save_map(map_data, output_path)
    print(f"Carte générée et sauvegardée dans {output_path}")
