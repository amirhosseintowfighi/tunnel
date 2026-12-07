// rea decompile_all
// name: main.packetIdentity
// address: 0x6d2f40
// body: available
// range: 0x6d2f40-0x6d30cd inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main_packetIdentity(__uint8 packet,string ~r0)

{
  byte bVar1;
  byte bVar2;
  byte *in_RAX;
  int iVar3;
  undefined1 *extraout_RAX;
  undefined1 *puVar4;
  byte *extraout_RAX_00;
  uint in_RCX;
  uint8 *ptr;
  uint extraout_RCX;
  uint uVar5;
  uint in_RBX;
  uint extraout_RBX;
  uint extraout_RBX_00;
  undefined1 *unaff_RBP;
  undefined1 *puVar6;
  uint uVar7;
  int unaff_R14;
  int key_len;
  uint8 *key_ptr;
  
  do {
                    /* Unresolved local var: int ihl@[???]
                       Unresolved local var: uint8 protocol@[???]
                       Unresolved local var: []uint8 key@[???] */
    puVar4 = (undefined1 *)register0x00000020;
    puVar6 = unaff_RBP;
    if (*(undefined1 **)(unaff_R14 + 0x10) < register0x00000020) {
      puVar6 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
      *(byte **)((int)register0x00000020 + 8) = in_RAX;
      if (in_RBX != 0) {
        bVar1 = *in_RAX;
        if (9 < in_RBX) {
          bVar2 = in_RAX[9];
          *(undefined8 *)((int)register0x00000020 + -0x35) = 0;
          *(undefined8 *)((int)register0x00000020 + -0x30) = 0;
          if (0x13 < in_RCX) {
            *(undefined8 *)((int)register0x00000020 + -0x35) = *(undefined8 *)(in_RAX + 0xc);
            *(byte *)((int)register0x00000020 + -0x2d) = bVar2;
            if ((*(ushort *)(in_RAX + 6) & 0x3f) != 0 || *(ushort *)(in_RAX + 6) >> 8 != 0) {
              *(undefined2 *)((int)register0x00000020 + -0x2c) = *(undefined2 *)(in_RAX + 4);
              iVar3 = 0xb;
              ptr = (uint8 *)((int)register0x00000020 + -0x35);
              goto LAB_006d307b;
            }
            if ((bVar2 != 6) && (bVar2 != 0x11)) {
              iVar3 = 9;
              ptr = (uint8 *)((int)register0x00000020 + -0x35);
              goto LAB_006d307b;
            }
            uVar7 = (uint)(bVar1 & 0xf) * 4;
                    /* Unresolved local var: int end@[???] */
            uVar5 = uVar7 + 4;
            if ((int)in_RBX < (int)(uVar7 + 4)) {
              uVar5 = in_RBX;
            }
            if (uVar7 <= uVar5) {
              iVar3 = uVar5 + (uint)(bVar1 & 0xf) * -4;
              uVar5 = iVar3 + 9;
              if (uVar5 < 0xe) {
                puVar4 = (undefined1 *)((int)register0x00000020 + -0x35);
              }
              else {
                *(int *)((int)register0x00000020 + -0x20) = iVar3;
                *(byte **)((int)register0x00000020 + -0x10) =
                     in_RAX + (uVar7 & (int)(uVar7 - in_RCX) >> 0x3f);
                *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6d303d;
                runtime_growslice((undefined1 *)((int)register0x00000020 + -0x35),uVar5,0xd,iVar3,
                                  (internal_abi_Type *)&DAT_00a8a798,
                                  *(runtime_slice *)((int)register0x00000020 + -0x60));
                puVar4 = extraout_RAX;
                uVar5 = extraout_RBX;
              }
              *(uint *)((int)register0x00000020 + -0x28) = uVar5;
              *(undefined1 **)((int)register0x00000020 + -0x18) = puVar4;
              *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6d3065;
              runtime_memmove();
              iVar3 = *(int *)((int)register0x00000020 + -0x28);
              ptr = *(uint8 **)((int)register0x00000020 + -0x18);
LAB_006d307b:
              *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6d3088;
              runtime_slicebytetostring
                        ((runtime_tmpBuf *)0x0,ptr,iVar3,
                         *(string *)((int)register0x00000020 + -0x60));
              return;
            }
            *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6d3093;
            runtime_panicBounds();
          }
          *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6d3098;
          runtime_panicBounds();
        }
        *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6d309d;
        runtime_panicBounds();
      }
      puVar4 = (undefined1 *)((int)register0x00000020 + -0x60);
      *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6d30a5;
      runtime_panicBounds();
      in_RAX = extraout_RAX_00;
      in_RCX = extraout_RCX;
      in_RBX = extraout_RBX_00;
    }
    *(byte **)(puVar4 + 8) = in_RAX;
    *(uint *)(puVar4 + 0x10) = in_RBX;
    *(uint *)(puVar4 + 0x18) = in_RCX;
    *(undefined8 *)(puVar4 + -8) = 0x6d30ba;
    runtime_morestack_noctxt();
    in_RAX = *(byte **)(puVar4 + 8);
    in_RBX = *(uint *)(puVar4 + 0x10);
    in_RCX = *(uint *)(puVar4 + 0x18);
    register0x00000020 = (BADSPACEBASE *)puVar4;
    unaff_RBP = puVar6;
  } while( true );
}

