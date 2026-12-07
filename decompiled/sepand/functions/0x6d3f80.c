// rea decompile_all
// name: main.poolFlow
// address: 0x6d3f80
// body: available
// range: 0x6d3f80-0x6d41dd inclusive
// range: 0x6d41e0-0x6d423d inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Ghidra Listing reports a terminal call at 0x6d41e0 to 0x44b280 runtime.panicdivide (external=false, thunk=false, hasNoReturn=true); fallthrough is excluded by Ghidra's flow model. This records Ghidra's FunctionManager flag, not an independent verification that the callee cannot return.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main_poolFlow(__uint8 packet,int count,int ~r0,string ~r1)

{
  uint uVar1;
  undefined2 uVar2;
  int iVar3;
  ushort uVar4;
  ushort uVar5;
  undefined4 extraout_EAX;
  int extraout_RAX;
  undefined1 *extraout_RAX_00;
  byte *extraout_RAX_01;
  uint in_RCX;
  undefined8 uVar6;
  uint extraout_RCX;
  uint extraout_RBX;
  undefined1 *puVar7;
  undefined1 *unaff_RBP;
  undefined1 *puVar8;
  undefined8 in_RDI;
  void *~r0_00;
  undefined8 extraout_RDI;
  dword dVar9;
  uint uVar10;
  int unaff_R14;
  uint8 b [6];
  uint8 a [6];
  int key_len;
  
  do {
                    /* Unresolved local var: int ihl@[???]
                       Unresolved local var: []uint8 key@[???] */
    puVar7 = (undefined1 *)register0x00000020;
    puVar8 = unaff_RBP;
    if (*(undefined1 **)(unaff_R14 + 0x10) < register0x00000020) {
      puVar8 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
      *(int *)((int)register0x00000020 + 8) = count;
      *(undefined4 *)((int)register0x00000020 + -0x2a) = 0;
      *(undefined2 *)((int)register0x00000020 + -0x26) = 0;
      *(undefined4 *)((int)register0x00000020 + -0x30) = 0;
      *(undefined2 *)((int)register0x00000020 + -0x2c) = 0;
      if (0xf < in_RCX) {
        if ((byte *)((int)register0x00000020 + -0x2a) != (byte *)(count + 0xc)) {
          *(undefined4 *)((int)register0x00000020 + -0x2a) = *(undefined4 *)(count + 0xc);
        }
        if (0x13 < in_RCX) {
          if ((byte *)((int)register0x00000020 + -0x30) != (byte *)(count + 0x10)) {
            *(undefined4 *)((int)register0x00000020 + -0x30) = *(undefined4 *)(count + 0x10);
          }
          if (~r0 != 0) {
            *(undefined8 *)((int)register0x00000020 + 0x20) = in_RDI;
            *(int *)((int)register0x00000020 + 0x10) = ~r0;
            *(int *)((int)register0x00000020 + 8) = count;
            uVar4 = *(ushort *)(count + 6) << 8;
            uVar5 = *(ushort *)(count + 6) >> 8;
            *(ushort *)((int)register0x00000020 + -0x1e) = uVar4 | uVar5;
            if ((uVar4 & 0x3fff) != 0 || uVar5 != 0) goto LAB_006d40b1;
            if (9 < (uint)~r0) {
              if ((*(byte *)(count + 9) == 6) || (*(byte *)(count + 9) == 0x11)) {
                dVar9 = *(byte *)count & 0xf;
                uVar1 = (uint)dVar9 * 4 + 4;
                if (~r0 < (int)uVar1) goto LAB_006d40b1;
                uVar10 = (uint)dVar9 * 4 + 2;
                if (uVar10 <= in_RCX) {
                  if ((byte *)(count + (uint)dVar9 * 4) != (byte *)((int)register0x00000020 + -0x26)
                     ) {
                    *(undefined2 *)((int)register0x00000020 + -0x26) =
                         *(undefined2 *)(count + (uint)dVar9 * 4);
                  }
                  if (uVar10 <= uVar1) {
                    if ((byte *)(count + (uint)dVar9 * 4 + 2) !=
                        (byte *)((int)register0x00000020 + -0x2c)) {
                      *(undefined2 *)((int)register0x00000020 + -0x2c) =
                           *(undefined2 *)(count + (uint)dVar9 * 4 + 2);
                    }
                    goto LAB_006d40b1;
                  }
                  goto LAB_006d41ea;
                }
              }
              else {
LAB_006d40b1:
                *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6d40c9;
                internal_bytealg_Compare();
                if (0 < extraout_RAX) {
                  *(undefined4 *)((int)register0x00000020 + -0x24) =
                       *(undefined4 *)((int)register0x00000020 + -0x2a);
                  *(undefined2 *)((int)register0x00000020 + -0x20) =
                       *(undefined2 *)((int)register0x00000020 + -0x26);
                  *(undefined4 *)((int)register0x00000020 + -0x2a) =
                       *(undefined4 *)((int)register0x00000020 + -0x30);
                  *(undefined2 *)((int)register0x00000020 + -0x26) =
                       *(undefined2 *)((int)register0x00000020 + -0x2c);
                  *(undefined4 *)((int)register0x00000020 + -0x30) =
                       *(undefined4 *)((int)register0x00000020 + -0x24);
                  *(undefined2 *)((int)register0x00000020 + -0x2c) =
                       *(undefined2 *)((int)register0x00000020 + -0x20);
                }
                *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6d4117;
                runtime_makeslice((internal_abi_Type *)&DAT_00a8a798,0,0x10,~r0_00);
                if (9 < *(uint *)((int)register0x00000020 + 0x10)) {
                  iVar3 = *(int *)((int)register0x00000020 + 8);
                  *extraout_RAX_00 = *(undefined1 *)(iVar3 + 9);
                  uVar2 = *(undefined2 *)((int)register0x00000020 + -0x26);
                  *(undefined4 *)(extraout_RAX_00 + 1) =
                       *(undefined4 *)((int)register0x00000020 + -0x2a);
                  *(undefined2 *)(extraout_RAX_00 + 5) = uVar2;
                  uVar2 = *(undefined2 *)((int)register0x00000020 + -0x2c);
                  *(undefined4 *)(extraout_RAX_00 + 7) =
                       *(undefined4 *)((int)register0x00000020 + -0x30);
                  *(undefined2 *)(extraout_RAX_00 + 0xb) = uVar2;
                  if ((*(ushort *)((int)register0x00000020 + -0x1e) & 0x3fff) == 0) {
                    extraout_RAX_00[0xd] = 0;
                    uVar6 = 0xe;
                  }
                  else {
                    uVar2 = *(undefined2 *)(iVar3 + 4);
                    extraout_RAX_00[0xd] = 1;
                    *(undefined2 *)(extraout_RAX_00 + 0xe) = uVar2;
                    uVar6 = 0x10;
                  }
                  *(undefined8 *)((int)register0x00000020 + -0x18) = uVar6;
                  *(undefined1 **)((int)register0x00000020 + -0x10) = extraout_RAX_00;
                  *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6d4199;
                  hash_crc32_ChecksumIEEE
                            (*(__uint8 *)((int)register0x00000020 + -0x60),(uint32)extraout_RAX_00);
                  if ((sdword)*(undefined8 *)((int)register0x00000020 + 0x20) == 0) {
                    /* WARNING: Subroutine does not return */
                    *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6d41e5;
                    runtime_panicdivide();
                  }
                  *(undefined4 *)((int)register0x00000020 + -0x1c) = extraout_EAX;
                  *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6d41ba;
                  runtime_slicebytetostring
                            ((runtime_tmpBuf *)0x0,*(uint8 **)((int)register0x00000020 + -0x10),
                             *(int *)((int)register0x00000020 + -0x18),
                             *(string *)((int)register0x00000020 + -0x60));
                  return;
                }
                *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6d41ea;
                runtime_panicBounds();
LAB_006d41ea:
                *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6d41ef;
                runtime_panicBounds();
              }
              *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6d41f4;
              runtime_panicBounds();
            }
            *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6d41f9;
            runtime_panicBounds();
          }
          *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6d41fe;
          runtime_panicBounds();
        }
        *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6d4205;
        runtime_panicBounds();
      }
      puVar7 = (undefined1 *)((int)register0x00000020 + -0x60);
      *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6d420a;
      runtime_panicBounds();
      count = (int)extraout_RAX_01;
      in_RCX = extraout_RCX;
      ~r0 = extraout_RBX;
      in_RDI = extraout_RDI;
    }
    *(int *)(puVar7 + 8) = count;
    *(int *)(puVar7 + 0x10) = ~r0;
    *(uint *)(puVar7 + 0x18) = in_RCX;
    *(undefined8 *)(puVar7 + 0x20) = in_RDI;
    *(undefined8 *)(puVar7 + -8) = 0x6d4225;
    runtime_morestack_noctxt();
    count = *(int *)(puVar7 + 8);
    ~r0 = *(int *)(puVar7 + 0x10);
    in_RCX = *(uint *)(puVar7 + 0x18);
    in_RDI = *(undefined8 *)(puVar7 + 0x20);
    register0x00000020 = (BADSPACEBASE *)puVar7;
    unaff_RBP = puVar8;
  } while( true );
}

