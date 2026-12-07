// rea decompile_all
// name: main.canonicalTCPKey
// address: 0x6d05e0
// body: available
// range: 0x6d05e0-0x6d07f2 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main_canonicalTCPKey(__uint8 packet,uint8 ~r0 [13],bool ~r1)

{
  undefined7 in_register_00000001;
  byte *pbVar1;
  int extraout_RAX;
  byte *extraout_RAX_00;
  uint in_RCX;
  uint extraout_RCX;
  dword dVar2;
  uint uVar3;
  int in_RBX;
  int extraout_RBX;
  undefined1 *puVar4;
  undefined1 *unaff_RBP;
  undefined1 *puVar5;
  int unaff_R14;
  uint8 key [13];
  uint8 b [6];
  uint8 a [6];
  
  pbVar1 = (byte *)CONCAT71(in_register_00000001,~r1);
  do {
                    /* Unresolved local var: int ihl@[???] */
    puVar4 = (undefined1 *)register0x00000020;
    puVar5 = unaff_RBP;
    if (*(undefined1 **)(unaff_R14 + 0x10) < register0x00000020) {
      puVar5 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
      *(byte **)((int)register0x00000020 + 0x18) = pbVar1;
      *(undefined8 *)((int)register0x00000020 + 8) = 0;
      *(undefined8 *)((int)register0x00000020 + 0xd) = 0;
      *(undefined8 *)((int)register0x00000020 + -0x27) = 0;
      *(undefined8 *)((int)register0x00000020 + -0x22) = 0;
      if ((in_RBX < 0x14) || (pbVar1[9] != 6)) {
        *(undefined8 *)((int)register0x00000020 + 8) =
             *(undefined8 *)((int)register0x00000020 + -0x27);
        *(undefined8 *)((int)register0x00000020 + 0xd) =
             *(undefined8 *)((int)register0x00000020 + -0x22);
        return;
      }
      dVar2 = *pbVar1 & 0xf;
      uVar3 = (uint)dVar2 * 4;
      if ((uVar3 < 0x14) || (in_RBX < (int)(uVar3 + 4))) {
        *(undefined8 *)((int)register0x00000020 + 8) =
             *(undefined8 *)((int)register0x00000020 + -0x27);
        *(undefined8 *)((int)register0x00000020 + 0xd) =
             *(undefined8 *)((int)register0x00000020 + -0x22);
        return;
      }
      *(undefined4 *)((int)register0x00000020 + -0x14) = 0;
      *(undefined2 *)((int)register0x00000020 + -0x10) = 0;
      *(undefined4 *)((int)register0x00000020 + -0x1a) = 0;
      *(undefined2 *)((int)register0x00000020 + -0x16) = 0;
      if ((byte *)((int)register0x00000020 + -0x14) != pbVar1 + 0xc) {
        *(undefined4 *)((int)register0x00000020 + -0x14) = *(undefined4 *)(pbVar1 + 0xc);
      }
      if (uVar3 + 2 <= in_RCX) {
        if (pbVar1 + (uint)dVar2 * 4 != (byte *)((int)register0x00000020 + -0x10)) {
          *(undefined2 *)((int)register0x00000020 + -0x10) =
               *(undefined2 *)(pbVar1 + (uint)dVar2 * 4);
        }
        if ((byte *)((int)register0x00000020 + -0x1a) != pbVar1 + 0x10) {
          *(undefined4 *)((int)register0x00000020 + -0x1a) = *(undefined4 *)(pbVar1 + 0x10);
        }
        if (uVar3 + 2 <= uVar3 + 4) {
          if (pbVar1 + (uint)dVar2 * 4 + 2 != (byte *)((int)register0x00000020 + -0x16)) {
            *(undefined2 *)((int)register0x00000020 + -0x16) =
                 *(undefined2 *)(pbVar1 + (uint)dVar2 * 4 + 2);
          }
          *(undefined8 *)((int)register0x00000020 + -0x60) = 0x6d0738;
          internal_bytealg_Compare();
          if (0 < extraout_RAX) {
            *(undefined4 *)((int)register0x00000020 + -0xe) =
                 *(undefined4 *)((int)register0x00000020 + -0x14);
            *(undefined2 *)((int)register0x00000020 + -10) =
                 *(undefined2 *)((int)register0x00000020 + -0x10);
            *(undefined4 *)((int)register0x00000020 + -0x14) =
                 *(undefined4 *)((int)register0x00000020 + -0x1a);
            *(undefined2 *)((int)register0x00000020 + -0x10) =
                 *(undefined2 *)((int)register0x00000020 + -0x16);
            *(undefined4 *)((int)register0x00000020 + -0x1a) =
                 *(undefined4 *)((int)register0x00000020 + -0xe);
            *(undefined2 *)((int)register0x00000020 + -0x16) =
                 *(undefined2 *)((int)register0x00000020 + -10);
          }
          *(undefined1 *)((int)register0x00000020 + -0x27) = 6;
          *(undefined4 *)((int)register0x00000020 + -0x26) =
               *(undefined4 *)((int)register0x00000020 + -0x14);
          *(undefined2 *)((int)register0x00000020 + -0x22) =
               *(undefined2 *)((int)register0x00000020 + -0x10);
          *(undefined4 *)((int)register0x00000020 + -0x20) =
               *(undefined4 *)((int)register0x00000020 + -0x1a);
          *(undefined2 *)((int)register0x00000020 + -0x1c) =
               *(undefined2 *)((int)register0x00000020 + -0x16);
          *(undefined8 *)((int)register0x00000020 + 8) =
               *(undefined8 *)((int)register0x00000020 + -0x27);
          *(undefined8 *)((int)register0x00000020 + 0xd) =
               *(undefined8 *)((int)register0x00000020 + -0x22);
          return;
        }
        *(undefined8 *)((int)register0x00000020 + -0x60) = 0x6d07c5;
        runtime_panicBounds();
      }
      puVar4 = (undefined1 *)((int)register0x00000020 + -0x58);
      *(undefined8 *)((int)register0x00000020 + -0x60) = 0x6d07ca;
      runtime_panicBounds();
      pbVar1 = extraout_RAX_00;
      in_RCX = extraout_RCX;
      in_RBX = extraout_RBX;
    }
    *(byte **)(puVar4 + 0x18) = pbVar1;
    *(int *)(puVar4 + 0x20) = in_RBX;
    *(uint *)(puVar4 + 0x28) = in_RCX;
    *(undefined8 *)(puVar4 + -8) = 0x6d07df;
    runtime_morestack_noctxt();
    pbVar1 = *(byte **)(puVar4 + 0x18);
    in_RBX = *(int *)(puVar4 + 0x20);
    in_RCX = *(uint *)(puVar4 + 0x28);
    register0x00000020 = (BADSPACEBASE *)puVar4;
    unaff_RBP = puVar5;
  } while( true );
}

